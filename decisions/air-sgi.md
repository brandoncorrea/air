# air-sgi — The unknown cover's browser test failed once on GitHub: the base map seemed to show through

## D1. The browser tests rasterize the page on the CPU

The test failed, not the cover. In Playwright's Linux image, on 4 CPUs with 2 workers as
on GitHub, the check that nothing of the base map shows through mismatched 5 times in
150, always on the same 38 device pixels: the anti-aliased outer row of the cover card's
top border, where it blends with the card's white and the grey stripe under it, one
level apart either way round. With the base map left in place on both loads it
mismatched as often, on the same pixels, so the base map plays no part. Chromium's GPU
rasterization through SwiftShader drew that edge a shade apart from load to load: with
`--disable-gpu-rasterization` it mismatched in none of 150, beside a control that
mismatched in 35. macOS never showed it, in 200 runs. The bake-off's covers failed the
same way, at their cards' border edges, and the flag steadies them too.

The check stays exact, and a cover at 0.99 opacity still fails it. Weighed: allowing a
level's difference, which loosens the check and could pass a faint enough cover; and
changing the cover so no edge falls between device pixels, which is the owner's design
to choose and couldn't hold at every pixel ratio.

## D2. The failure was reproduced in Docker, under R17

R17 lets an agent test the UI locally, Docker included; its consequence names the UI's
image. The failure showed only on Linux, so this bead ran the UI's browser tests in
Playwright's Linux image (`mcr.microsoft.com/playwright:v1.66.0-noble`), reading that as
testing the UI locally, the owner's words. It started Docker Desktop and quit it when
done.
