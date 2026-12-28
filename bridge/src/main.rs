// SPDX-License-Identifier: AGPL-3.0-only
// One process and one shared AAC timeline per AirPlay session. The caller
// authorizes destinations, owns the encoder and never supplies shell commands.
use cozyting_core::{
    clock::now_us, discovery,
    session::{CapturedAu, CastConfig, CastSession, ChannelSource},
};
use sha2::{Digest, Sha256};
use std::io::{self, Read, Write};
use std::net::{Ipv4Addr, UdpSocket};
use std::sync::mpsc::{sync_channel, RecvTimeoutError, TrySendError};
use std::sync::{Arc, atomic::{AtomicU64, Ordering}};
use std::time::Duration;

fn private(raw: &str) -> Result<Ipv4Addr, ()> {
    raw.parse::<Ipv4Addr>().ok().filter(Ipv4Addr::is_private).ok_or(())
}

// Only return the display name and a pseudonymous key. Do not forward
// raw TXT records, account/device identifiers or arbitrary control bytes.
fn discover(host: Ipv4Addr, ms: u64) -> Result<(), ()> {
    let devices = discovery::browse(host, Duration::from_millis(ms)).map_err(|_| ())?;
    for speaker in devices.into_iter().take(96) {
        let Some(ip) = speaker.ipv4 else { continue };
        if !ip.is_private() || ip == host || !speaker.advertises_miplay()
            || speaker.instance.trim().is_empty() {
            continue;
        }
        let id = speaker.txt.iter()
            .find(|(k, v)| k.eq_ignore_ascii_case("idHash") && !v.trim().is_empty())
            .map(|(_, v)| v.as_str()).unwrap_or(&speaker.instance);
        let key = Sha256::digest(id.as_bytes());
        let name: String = speaker.display_name().chars()
            .filter(|c| !c.is_control()).take(40).collect();
        println!("{key:x}\t{ip}\t{name}");
    }
    Ok(())
}

fn next_frame(input: &mut impl Read) -> Result<Option<Vec<u8>>, ()> {
    let mut h = [0u8; 7];
    if input.read(&mut h[..1]).map_err(|_| ())? == 0 {
        return Ok(None);
    }
    input.read_exact(&mut h[1..]).map_err(|_| ())?;
    // MPEG-4 or MPEG-2, CRC absent, AAC-LC, 48 kHz, stereo, one raw AU.
    let len = ((usize::from(h[3]) & 3) << 11) | (usize::from(h[4]) << 3) | usize::from(h[5] >> 5);
    if h[0] != 0xff || h[1] & 0xf7 != 0xf1 || h[2] & 0xfd != 0x4c
        || h[3] & 0xc0 != 0x80 || h[6] & 3 != 0 || len <= h.len() {
        return Err(());
    }
    let mut data = vec![0; len - h.len()];
    input.read_exact(&mut data).map_err(|_| ())?;
    Ok(Some(data))
}

fn destinations(host: Ipv4Addr, raw: &[String]) -> Result<Vec<Ipv4Addr>, ()> {
    if !(1..=6).contains(&raw.len()) { return Err(()); }
    let mut targets = Vec::new();
    for item in raw {
        let ip = private(item)?;
        if ip == host || targets.contains(&ip) { return Err(()); }
        // Check the same kernel route the upstream TCP client will use.
        let route = UdpSocket::bind("0.0.0.0:0").map_err(|_| ())?;
        route.connect((ip, 8899)).map_err(|_| ())?;
        if route.local_addr().map_err(|_| ())?.ip() != host { return Err(()); }
        targets.push(ip);
    }
    Ok(targets)
}

fn cast(ips: &[Ipv4Addr], delay_ms: i64) -> Result<(), ()> {
    let mut cfg = CastConfig::default();
    cfg.identity.source_name = "HeyPlay".into();
    cfg.identity.ref_function = if ips.len() > 1 { "multi_room" } else { "single_room" }.into();
    cfg.playback_delay_us = delay_ms * 1000;
    // Modern speakers in this build use CozyTing's Safety session. We do
    // not set a speaker's hardware volume or retry with weaker settings.
    cfg.auth = cozyting_core::session::AuthMode::Safety;
    let (tx, rx) = sync_channel(32);
    // CastSession::start needs fresh frames before returning: it discards
    // the connect-time backlog, prewarms, then agrees on a shared offset.
    let dropped = Arc::new(AtomicU64::new(0));
    let overflow = dropped.clone();
    let (end, status) = sync_channel(1);
    std::thread::spawn(move || {
        let mut input = io::stdin().lock();
        let result = (|| {
            while let Some(aac) = next_frame(&mut input)? {
                let au = CapturedAu { capture_us: now_us(), aac };
                match tx.try_send(au) {
                    Ok(()) => {}
                    Err(TrySendError::Full(_)) => { overflow.fetch_add(1, Ordering::Relaxed); }
                    Err(TrySendError::Disconnected(_)) => return Err(()),
                }
            }
            Ok(())
        })();
        drop(tx);
        let _ = end.send(result);
    });
    let (session, _) = CastSession::start(ips, Box::new(ChannelSource(rx)), cfg).map_err(|_| ())?;
    let baseline = dropped.load(Ordering::Relaxed);
    let mut out = io::stdout().lock();
    let result = (|| {
        writeln!(out, "ready").map_err(|_| ())?;
        out.flush().map_err(|_| ())?;
        let mut previous = vec![0; ips.len()];
        loop {
            match status.recv_timeout(Duration::from_millis(500)) {
                Ok(eof) => return eof,
                Err(RecvTimeoutError::Disconnected) => return Err(()),
                Err(RecvTimeoutError::Timeout) => {}
            }
            let mut mask = 0usize;
            for s in session.stats() {
                if let Some(i) = ips.iter().position(|ip| s.ip == ip.to_string()) {
                    if s.phase == "streaming" && s.aus_written > previous[i]
                        && s.error.is_none() && !s.external_takeover {
                        mask |= 1 << i;
                    }
                    previous[i] = s.aus_written;
                }
            }
            let lost = dropped.load(Ordering::Relaxed) - baseline;
            writeln!(out, "sent {mask} {lost}").map_err(|_| ())?;
            out.flush().map_err(|_| ())?;
        }
    })();
    session.stop();
    result
}

fn run(args: &[String]) -> Result<(), ()> {
    match args {
        [op, host, ms] if op == "scan" => {
            let ms = ms.parse().map_err(|_| ())?;
            if !(400..=3000).contains(&ms) { return Err(()); }
            discover(private(host)?, ms)
        }
        [op, host, delay, ips @ ..] if op == "play" => {
            let delay = delay.parse().map_err(|_| ())?;
            if !matches!(delay, 150 | 250 | 350) { return Err(()); }
            cast(&destinations(private(host)?, ips)?, delay)
        }
        _ => Err(()),
    }
}

fn main() {
    if run(&std::env::args().skip(1).collect::<Vec<_>>()).is_err() {
        std::process::exit(1);
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn complete_au_only() {
        let mut frame = cozyting_core::media::adts::prepend_adts(&[42, 55]);
        assert_eq!(next_frame(&mut &frame[..]), Ok(Some(vec![42, 55])));
        frame[1] = 0xf1;
        assert_eq!(next_frame(&mut &frame[..]), Ok(Some(vec![42, 55])));
        assert_eq!(next_frame(&mut &frame[..0]), Ok(None));
        for n in 1..frame.len() { assert!(next_frame(&mut &frame[..n]).is_err()); }
        for (index, xor) in [(0, 1), (1, 1), (2, 4), (3, 0x80), (6, 1)] {
            let mut bad = frame.clone();
            bad[index] ^= xor;
            assert!(next_frame(&mut &bad[..]).is_err());
        }
    }
    #[test]
    fn reject_unscoped_hosts() {
        for ip in ["127.0.0.1", "8.8.8.8", "0.0.0.0", "::1", "224.0.0.251", "foo"] {
            assert!(private(ip).is_err());
        }
        let host = private("192.168.1.2").unwrap();
        assert!(destinations(host, &[]).is_err());
        assert!(destinations(host, &[host.to_string()]).is_err());
    }
}
