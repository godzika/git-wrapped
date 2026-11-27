# Records assets/demo.gif for the README with VHS:
#   https://github.com/charmbracelet/vhs
#
#   go install . && vhs demo.tape
#
# It uses --demo, so no real repositories end up in the GIF.

Output assets/demo.gif

Require git-wrapped

Set Shell "bash"
Set FontSize 15
Set Width 1200
Set Height 760
Set Padding 24
Set Theme "Catppuccin Mocha"
Set TypingSpeed 60ms

Type "git wrapped --demo --story"
Sleep 500ms
Enter
Sleep 3s

# Step through all 12 slides.
Right
Sleep 2.2s
Right
Sleep 2.2s
Right
Sleep 3s
Right
Sleep 2.5s
Right
Sleep 2.2s
Right
Sleep 2.2s
Right
Sleep 2.2s
Right
Sleep 2.2s
Right
Sleep 2.2s
Right
Sleep 3s
Right
Sleep 3s

Type "q"
Sleep 3s
