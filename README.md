# Writeout

Create visual novels with a simple text file.

A single character on the beginning of each line specifies its meaning. See [Command summary](#command-summary) for a quick reference, or read the walkthrough for a more detailed explanation.

This software uses [raylib-go](https://github.com/gen2brain/raylib-go).

## Walkthrough

### Writeout

The main feature of making text appear in the *textbox* (by default, the bottom rectangle, as seen [here](#names-of-areas)) character by character is referred to as **writeout**.

A basic writeout which pauses after finishing and waits for a keypress starts with a `'` (single quotation mark). To include linebreaks, use `\` (backslash) in the text.<br>
Example: `'This writeout\contains\three lines.`

A `,` (comma) instead of the `'` continues to the next line after the writeout finishes. A `` ` `` (backtick) makes the text appear immediately.

### Moving around

To mark a position in the source, use `@` (at). You can always go back to this line with `=` (equals).

Example:

```
@marked position
'This will be printed indefinitely.
=marked position
```

By default, `=start` goes to the first line and `=exit` to the last (and thus exits).

### Options

To make the user select from a list of marked positions, use `"` (double quotation mark), enclose the letters that can be typed to select options in `<>` (angle brackets), then list the corresponding target positions in order, each separated by a `|` (pipe). Note that the angle brackets are not shown.

Example:

```
"Do you choose option <A> or <B>? | option a | option b
@option a
'You chose option A.
=exit
@option b
'You chose option B.
```

> Note that without `=exit`, `option b` would automatically follow after `option a`.

Use a `;` (semicolon) instead of `"` to show the text immediately.

### Decoration

To display a *background*, use `_` (underscore) followed by the path to the background image. The background can also be faded in with a `/` (slash) or out with a `\` (backslash).

You can also set a *picture* to be displayed next to the *textbox* with a `-` (hyphen) plus the path.

To display a *label* above the *textbox*, use a `:` (colon) followed by the *label*'s text.

The font's properties can also be changed. Use `#` (hashtag) to set the font, `s` (lowercase s) to set its size and `%` (percent) followed by a hexadecimal value to set the color.

### Audio

To play a sound effect, use a `^` (caret).

A (short) sound (the sound of printing) can be set that is played repeatedly during writeout using an `*` (asterisk).

Music can play in the background. To set it, use a `~` (tilde). Use angle brackets to fade music in (`>`) or out (`<`)

### Miscellaneous

Variables can be set with `+` (plus) and unset with `0` (zero). A `?` (question mark) skips the following line if the provided variable is **not** set.

A `w` (lowercase w) waits the given amount of seconds (measured from the **last interaction**) before continuing.

Other options can be set using `$` (dollar sign). To set the option, use `$option`, to unset it, use `$nooption`. A list of options follows:

- `frame` show frame around textbox (default: true)
- `labelframe` show frame around label (default: true)
- `pictureframe` show frame around picture (default: true)
- `framebg` show background in a frame (default: false)
- `center` textbox at center (default: false)

## Command summary

- `'` writeout (and pause until keypress)
- `"` writeout with options (example: `"Option <A> or <B>? | op_a | op_b`)
- `,` writeout and continue immediately when finished
- `` ` `` write immediately
- `;` write immediately with options
- `~` set music (alone on line to turn off music)
- `<` fade out music
- `>` fade in music
- `^` play sound effect
- `@` mark position
- `=` go to position
- `:` set label
- `-` set picture
- `_` set background
- `\` fade out background
- `/` fade in background
- `$` set option
- `#` set font
- `s` set font size
- `%` set text color (hexadecimal)
- `+` set variable
- `?` check variable (if not set, skip next line)
- `0` unset variable
- `w` await seconds since last interaction
- `*` set write sound

## Names of areas

![Names of areas](res/areas.png)