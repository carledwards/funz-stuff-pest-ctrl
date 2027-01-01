# Pest-CTRL

You are an exterminator who can shrink. Every pest is too quick or too many for anyone
tall, so get small and catch each one its own way. Nothing gets hurt. A game for the
terminal, written in Go and drawn with half-block pixels.

Pick a job:

1. **The mouse**: lure it with cheese, jump on its back, and ride it into the box.
   Quietly: there is a cat asleep in the sun.
2. **The ants**: they live in a potted plant. Climb in, steal a lump of their sugar, and
   lead the colony into a trap. Each trap works once, and a spider moves about between
   trips. Watch your rear-view mirror.

**[Play it in your browser](https://carledwards.github.io/funz-stuff-pest-ctrl/)**, on a
computer or a phone.

![Riding the mouse](docs/screenshots/mouse.png)
![The cat on its rounds](docs/screenshots/cat.png)
![Leading the ants to a trap](docs/screenshots/ants.png)
![The spider](docs/screenshots/spider.png)
![Inside the plant pot](docs/screenshots/jungle.png)

## Play in a terminal

Needs Go 1.22 or later.

    go run .

| Key | |
|---|---|
| up / down (or W/S) | walk |
| left / right | turn; lean, when you are riding |
| A / D | sidestep |
| shift + up / down (or R / F) | look up and down |
| space | jump, grab sugar, shut the lid; hold on tight, when riding |
| C | jump |
| Z | shrink, or grow back |
| G | put down cheese, or a crumb to distract the ants |
| P or esc | pause; then Q quits |

- The mouse only sees what is in front of it. Come up from **behind** and jump.
- **Leaning** steers the mouse, but you slide the way you lean. Ease off in time.
- Its **ears twitch** on the side it is about to throw you. Lean the other way.
- Keep away from **low gaps**. It fits under the cupboards, and you don't.
- **Ants can't jump.** Hop over a pencil, or off the rim of the pot, and they go round.
- **Only the ants following you** go into a trap, so it takes more than one trip. The
  counter at the top shows how many are at the plant, behind you, caught, and eaten.
- **The spider** takes ants off the back of your trail, and wraps you up if you get too
  close. Its web slows everyone down; you can jump it. It stays away from a crumb with
  ants around it. Every ant it gets costs you money, but the job still gets done.
- **Grow back** once you have caught some, and you are paid for what you have.
- **The cat** gets up for a stroll now and then. It only sees what is in front of it,
  which is marked on the floor. Stay behind it, get under something, or stand still if
  it is far off. The mouse keeps away while it is near.
- **Noise wakes it** too: jumping close by, falling off, and above all a mouse running
  into things. Once it is after you, hide under something low until it loses interest.
  It crouches before it pounces, so you can still step aside.
- Some ants are quick and some are slow. **Race ahead** and the slow ones give up (they
  flash red first); **dawdle** and the quick ones catch you.

Needs a terminal of at least 64x20 with true colour. 100x30 or more looks best.
Terminals that report key releases (Ghostty, kitty, WezTerm, recent iTerm2) feel best;
elsewhere, each press lasts for a moment.

## How it works

Each room is one grid of ten-centimetre cells, and shrinking only moves your eyes
from 1.6 metres up to five centimetres. `house.go` is the rooms, `mouse.go` the mouse
and the ride, `ants.go` the colony, `cat.go` and `spider.go` what is after you, `game.go` the rest of the rules. `render.go` walks one ray per column
through the grid: once for floors and walls, and again for anything with a gap under it.

The browser version is the same Go code built as WebAssembly, drawn on a canvas by
`web/term.js`. `make` builds it and serves it at http://localhost:8765. Every push to
`main` tests it and publishes it to GitHub Pages.

## Test

    go test .

Two of the tests do whole jobs, with the same rules and controls you have.

## License

MIT — see [LICENSE](LICENSE).
