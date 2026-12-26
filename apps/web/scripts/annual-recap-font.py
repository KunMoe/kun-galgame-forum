"""Cut the annual recap's display font down to the characters it sets.

    python3 scripts/annual-recap-font.py [NotoSerifCJK-Black.ttc]

Needs fonttools and brotli. The characters are read out of the constants, so
run it again after changing a page title, a persona or a unit;
annualRecap.spec.ts fails until the character list matches. Noto Serif CJK is
licensed under the SIL Open Font License.
"""

import re
import sys
from pathlib import Path

from fontTools import subset
from fontTools.ttLib import TTCollection

web = Path(__file__).resolve().parent.parent
source = sys.argv[1] if len(sys.argv) > 1 else "/usr/share/fonts/noto-cjk/NotoSerifCJK-Black.ttc"

text = "".join(chr(c) for c in range(0x20, 0x7F)) + (
    "部份天秒道次点萌个条目句共题资源喜欢评分致偷看的一年从头开始排行榜回论坛写给鲲称号终总结明年再来开关"
)
for name in ("annualRecap.ts", "annualRecapScene.ts"):
    body = (web / "app/constants" / name).read_text()
    text += "".join(re.findall(r"(?:title|unit|name): '([^']*)'", body))
chars = "".join(sorted(set(text)))

face = next(f for f in TTCollection(source).fonts if f["name"].getDebugName(1).startswith("Noto Serif CJK SC"))
options = subset.Options(flavor="woff2", layout_features=["kern", "vert", "vrt2"], name_IDs=["*"], notdef_outline=True)
cutter = subset.Subsetter(options)
cutter.populate(text=chars)
cutter.subset(face)
face.flavor = "woff2"
out = web / "public/fonts/annual-recap.woff2"
face.save(out)
(web / "app/constants/annualRecapFont.json").write_text('{ "characters": %s }\n' % __import__("json").dumps(chars, ensure_ascii=False))
print(out, out.stat().st_size // 1024, "KB,", len(chars), "characters")
