# Records demo.gif. Run "vhs demo.tape" in this folder, then delete the
# downloaded theme-monokai folder.
Output demo.gif

Require gitdir
Require tree

Set Shell bash
Set FontSize 20
Set Width 1100
Set Height 600
Set Padding 24
Set TypingSpeed 35ms

Type "gitdir https://github.com/microsoft/vscode/tree/main/extensions/theme-monokai"
Sleep 700ms
Enter
Wait+Screen@30s /HEAD is now at/
Sleep 2s

Type "clear && tree theme-monokai"
Sleep 300ms
Enter
Sleep 4s
