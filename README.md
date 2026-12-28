<img src="docs/icon.png" width="88" alt="">

# Pick123

**1,000 photos after an event? Sort them with three keys.**

Press **1** for good, **2** for maybe, **3** for bad. Pick123 moves the photos into three folders and helps you find the dark, blurry and look-alike ones.

### [Download for Windows](https://github.com/JasonNababan/pick123/releases/latest/download/Pick123-Setup.exe)

Free. No account. Your photos never leave your computer.

![Pick123 sorting a folder of photos](docs/demo.gif)

## Install

1. Download **Pick123-Setup.exe** with the link above and open it.
2. Windows may show a blue "Windows protected your PC" window, because this small free app has no paid certificate. Click **More info**, then **Run anyway**.
3. Pick123 opens. You also get an icon on the desktop.

Works on Windows 10 and 11. No administrator password needed.

## How to use it

1. **Drop a folder** into the window. You can also right-click a folder and choose *Sort with Pick123* (on Windows 11, under *Show more options*).
2. **Press 1, 2 or 3** for each photo. The next one opens by itself.
3. **Press Enter.** The photos move into `Good`, `Maybe` and `Bad` inside your folder.

Nothing is deleted. Photos you did not mark stay where they are, and you can undo the move right after it.

| Key | What it does |
|---|---|
| `1` `2` `3` | Good, maybe, bad |
| `←` `→` | Look around without marking |
| `Backspace` | Undo the last mark |
| `Z` | Zoom to 100% to check focus |
| `L` | Light map |
| `Enter` | Finish |

You can stop any time. Open the same folder later and your marks are still there. For a second round, drop the `Maybe` folder.

## Let it find the bad ones

Pick123 checks the light, colour and focus of every photo. Click a filter above the photo to see only those, then mark them one by one or all at once.

- **Dark** and **Bright**: too little light, or detail lost in white
- **Blurry**: nothing in the photo is sharp
- **Odd colour**: much warmer or cooler than the rest of the folder
- **Look-alikes**: shots that are almost the same, with the sharpest one named

The **light map** (`L`) shows every photo as a dot, from dark to bright and from cool to warm. Drag a box around the dots you want to look at.

![Light map](docs/lightmap.png)

These are hints. A dark photo can still be your best one, so nothing is marked until you do it.

## Good to know

- Opens JPG and PNG. RAW files (ARW, CR2, CR3, NEF, RAF, DNG and others) move together with the JPG of the same name.
- HEIC, WEBP and TIFF files stay where they are.
- If a name is already taken in the target folder, the photo gets a number. Nothing is overwritten.

## For developers

The app is Go with a plain HTML interface, packed by [Wails](https://wails.io). To try it on a Mac or Linux computer, run `go run . /path/to/photos` and open http://127.0.0.1:4123. Every push builds the installer on GitHub, installs it on a clean Windows machine and sorts test photos with it.

MIT License. Font: [Barlow](https://github.com/jpt/barlow) (OFL). Demo photos: [scikit-image](https://scikit-image.org) and [scikit-learn](https://scikit-learn.org) sample images, including photos by [danielbuechele](https://www.flickr.com/photos/danielbuechele/) and [vultilion](https://www.flickr.com/photos/vultilion/), CC BY 2.0, edited for the demo.
