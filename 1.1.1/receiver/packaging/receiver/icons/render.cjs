// Development only. Run with @resvg/resvg-js 2.6.2 on the module path.
const { readFileSync, writeFileSync } = require('node:fs');
const { join } = require('node:path');
const { Resvg } = require('@resvg/resvg-js');
const source = readFileSync(join(__dirname, 'heyplay.svg'));
for (const size of [64, 256]) {
  const file = join(__dirname, size === 64 ? 'ICON.PNG' : 'ICON_256.PNG');
  const icon = new Resvg(source, {font:{loadSystemFonts:false}, fitTo: {mode:'width', value:size}}).render().asPng();
  if (process.argv.includes('--check')) {
    if (!icon.equals(readFileSync(file))) throw new Error('Regenerate ' + file);
  } else {
    writeFileSync(file, icon);
  }
}
