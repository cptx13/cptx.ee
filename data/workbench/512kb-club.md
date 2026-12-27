---
title: 512KB Club
icon: gauge
status: running
order: 11
summary: Keep the homepage of cptx.ee under 512 KB, uncompressed. On the green team since December 2026, at 98.22 KB.
link: https://512kb.club/
hardware: the cptx.ee VM
software: Firefox (network tab), git, Proton Mail, cptx.ee
---
## guide

Based on the [512KB Club FAQ](https://512kb.club/faq/).

1. **Weigh the homepage** in Firefox: open the network tab, tick "Disable cache", reload and wait for everything to load. The number that counts is the uncompressed size, not what was transferred.
2. **Find the team:** under 100 KB is green, under 250 KB orange, under 512 KB blue.
3. **Add the site to the club's list**, `_data/sites.yml` in its repository: domain, URL with the trailing slash, size in KB and the date it was checked.
4. **Send the change as a patch** by plain-text email to the club's mailing list, and wait for the maintainer to merge it.
5. **Show the banner** once the site is listed. The club blocks hotlinking, so the SVG is copied and served from this site; it sits in the footer.
6. **When the size changes**, weigh it again and send a new patch.

## notes

[![512KB Club: green team](/images/512kb-green-team.svg)](https://512kb.club/)

- Sent on 30 November 2026, listed by 7 December 2026 among the [blue team](https://512kb.club/#512).
- **Where the 351.72 KB goes:** the homepage HTML is about 230 KB, because it lists every post; the stylesheet 52 KB; two JetBrains Mono fonts 65 KB; four small scripts 4 KB. With gzip the whole page travels as about 27 KB.
- The banner adds 2.9 KB to every page, so the homepage now weighs about 354.5 KB.
- **12 December 2026, after the redesign: 81.12 KB.** The homepage shows the latest 10 posts instead of all of them (8 KB of HTML) and there are no web fonts any more. That is inside the green team's limit (under 100 KB); the next step is a new patch to the club (step 6).
- **Green team since December 2026, at 98.22 KB.** The update patch went in on 12 December; the club measured 98.22 KB, not my 88.76 KB, because Firefox also downloads the favicons (`favicon.ico` 7.2 KB and the 32 px PNG 1.7 KB) and the site counter can't see them.
- **27 December 2026: more room under 100 KB.** The `favicon.ico` link is gone (browsers take the small PNGs), and 8.3 KB of styles nothing used since the redesign came out of the stylesheet. The badge in the footer is now the green one (3.2 KB, copied from the club, never linked).
- Today's weight, measured at every deploy, is shown above.
