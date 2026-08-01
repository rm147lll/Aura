package main

//关注L.Narcissus喵谢谢喵。加入L.N喵，享受幸福人声喵。rm喵都快喵似了喵~~
import (
	"fmt"
	"image/color"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"

	"golang.design/x/hotkey"

	"fyne.io/fyne/v2/widget"
)

type mtheme struct {
	bgColor  color.Color
	btnColor color.Color
}

func (m *mtheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return m.bgColor
	case theme.ColorNameButton:
		return m.btnColor
	default:
		return theme.DefaultTheme().Color(name, variant)
	}
}

func (m mtheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (m mtheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (m mtheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}

func mhttp(w http.ResponseWriter, r *http.Request) {
	{
		fmt.Fprint(w, "L.Narcissus.This project was completed solely by RM.")
	}
} //防伪标签啊喵~

func main() {
	link, _ := url.Parse("http://localhost:8080/")

	mhotkeyOpen := hotkey.New([]hotkey.Modifier{hotkey.ModCtrl, hotkey.ModShift}, hotkey.KeyR)
	mhotkeyOpen.Register()

	imageData, _ := os.ReadFile("./style/imageData.txt")
	blueData, _ := os.ReadFile("./style/blue.txt")
	redData, _ := os.ReadFile("./style/red.txt")
	greenData, _ := os.ReadFile("./style/green.txt")
	transData, _ := os.ReadFile("./style/trans.txt")
	widthData, _ := os.ReadFile("./style/width.txt")
	heightData, _ := os.ReadFile("./style/height.txt")
	BlueData, _ := strconv.Atoi(string(blueData))
	RedData, _ := strconv.Atoi(string(redData))
	GreenData, _ := strconv.Atoi(string(greenData))
	TransData, _ := strconv.Atoi(string(transData))
	HeightData, _ := strconv.ParseFloat(string(heightData), 32)
	WidthData, _ := strconv.ParseFloat(string(widthData), 32)
	fmt.Println("test")

	mApp := app.New()
	mWin := mApp.NewWindow("ciallo~")

	mytheme := &mtheme{
		bgColor:  color.White,
		btnColor: color.RGBA{uint8(RedData), uint8(GreenData), uint8(BlueData), uint8(TransData)}}
	mApp.Settings().SetTheme(mytheme)

	bgimg := canvas.NewImageFromFile(string(imageData))
	bgimg.FillMode = canvas.ImageFillStretch
	bgimg.Translucency = 0.8
	bgimg.Resize(fyne.NewSize(float32(WidthData), float32(HeightData)))
	bgimg.Move(fyne.NewPos(0, 0))

	clock := widget.NewButton(" ", func() {
		mApp.OpenURL(link)
	})

	changeBgImg := widget.NewButton("change picture", func() {
		bgImgWin := mApp.NewWindow("change piture")
		bgImgWin.Resize(fyne.NewSize(240, 0))

		entrymain := widget.NewEntry()
		entrymain.SetPlaceHolder("give url(main)")
		entryjob := widget.NewEntry()
		entryjob.SetPlaceHolder("give url(job area)")

		savebg := widget.NewButton("save", func() {
			bgimg.File = " "
			bgimg.Refresh()

			bgimg.File = entrymain.Text
			bgimg.Refresh()

			os.WriteFile("./style/jobImage.txt", []byte(entryjob.Text), 0644)
			os.WriteFile("./style/imageData.txt", []byte(entrymain.Text), 0644)
		})
		contt := container.New(layout.NewVBoxLayout(), entrymain, entryjob, savebg)
		bgImgWin.SetContent(contt)
		bgImgWin.Show()
	})

	changeSize := widget.NewButton("change the windowS style", func() {
		imageData, _ = os.ReadFile("./style/imageData.txt")
		blueData, _ = os.ReadFile("./style/blue.txt")
		redData, _ = os.ReadFile("./style/red.txt")
		greenData, _ = os.ReadFile("./style/green.txt")
		transData, _ = os.ReadFile("./style/trans.txt")
		widthData, _ = os.ReadFile("./style/width.txt")
		heightData, _ = os.ReadFile("./style/height.txt")
		BlueData, _ = strconv.Atoi(string(blueData))
		RedData, _ = strconv.Atoi(string(redData))
		GreenData, _ = strconv.Atoi(string(greenData))
		TransData, _ = strconv.Atoi(string(transData))
		HeightData, _ = strconv.ParseFloat(string(heightData), 32)
		WidthData, _ = strconv.ParseFloat(string(widthData), 32)

		mWin.Resize(fyne.NewSize(float32(WidthData), float32(HeightData)))
		bgimg.Resize(fyne.NewSize(float32(WidthData), float32(HeightData)))
		variableWin := mApp.NewWindow("Change size")
		variableWin.Resize(fyne.NewSize(320, 0))
		variableWin.Show()

		getWidth := widget.NewEntry()
		getWidth.SetPlaceHolder(string(widthData) + "give the width.请务必输入，下同")

		getHeight := widget.NewEntry()
		getHeight.SetPlaceHolder(string(heightData) + "give the height")

		getcolorRed := widget.NewEntry()
		getcolorRed.SetPlaceHolder(string(redData) + "give the (red).rbg格式编号")
		getcolorBlue := widget.NewEntry()
		getcolorBlue.SetPlaceHolder(string(blueData) + "give the (blue)%")
		getcolorGreen := widget.NewEntry()
		getcolorGreen.SetPlaceHolder(string(greenData) + "give the (green)%")
		getcolorTrans := widget.NewEntry()
		getcolorTrans.SetPlaceHolder(string(transData) + "give the translusent")

		saveGet := widget.NewButton("save", func() {
			newWidth, _ := strconv.ParseFloat(getWidth.Text, 32)
			os.WriteFile("./style/width.txt", []byte(getWidth.Text), 0644)

			newHeight, _ := strconv.ParseFloat(getHeight.Text, 32)
			os.WriteFile("./style/height.txt", []byte(getHeight.Text), 0644)

			newRed, _ := strconv.Atoi(getcolorRed.Text)
			os.WriteFile("./style/red.txt", []byte(getcolorRed.Text), 0644)

			newBlue, _ := strconv.Atoi(getcolorBlue.Text)
			os.WriteFile("./style/blue.txt", []byte(getcolorBlue.Text), 0644)

			newGreen, _ := strconv.Atoi(getcolorGreen.Text)
			os.WriteFile("./style/green.txt", []byte(getcolorGreen.Text), 0644)

			newtrans, _ := strconv.Atoi(getcolorTrans.Text)
			os.WriteFile("./style/trans.txt", []byte(getcolorTrans.Text), 0644)

			newColor := color.RGBA{
				R: uint8(newRed),
				G: uint8(newGreen),
				B: uint8(newBlue),
				A: uint8(newtrans),
			}

			mytheme.btnColor = newColor
			mApp.Settings().SetTheme(mytheme)
			mWin.Resize(fyne.NewSize(float32(newWidth), float32(newHeight)))
			bgimg.Resize(fyne.NewSize(float32(newWidth), float32(newHeight)))
		})

		varcon := container.New(layout.NewVBoxLayout(), getWidth, getHeight, getcolorRed, getcolorBlue, getcolorGreen, getcolorTrans, saveGet)
		variableWin.SetContent(varcon)
	})

	quitfun := widget.NewButton("quit", func() {
		mApp.Quit()
	})

	startJob := widget.NewButton("New job", func() {
		jobWin := mApp.NewWindow(strconv.Itoa(time.Now().Day()) + strconv.Itoa(time.Now().Hour()) + strconv.Itoa(time.Now().Minute()))
		jobWin.Resize(fyne.NewSize(1582.0/3, 878.0/3))
		workingImage, _ := os.ReadFile("./style/jobImage.txt")
		jobBg := canvas.NewImageFromFile(string(workingImage))
		jobBg.FillMode = canvas.ImageFillStretch
		jobBg.Translucency = 0.8
		jobBg.Resize(fyne.NewSize(1582.0/3, 878.0/3))
		jobBg.Move(fyne.NewPos(0, 0))

		workingEntry := widget.NewEntry()
		workingEntry.SetPlaceHolder("write your moods!")
		workingEntry.Resize(fyne.NewSize(1582.0/3, 878.0*5/18))

		jobSave := widget.NewButton("save your atitude!", func() {
			newFile, _ := os.Create(strconv.Itoa(time.Now().Second()) + strconv.Itoa(time.Now().Nanosecond()) + ".txt")
			defer newFile.Close()
			newDATA := workingEntry.Text
			newFile.WriteString(newDATA)
		})
		jobSave.Resize(fyne.NewSize(1582.0/3, 878.0/18))
		jobSave.Move(fyne.NewPos(0, 878.0*5/18))

		jobCon := container.NewWithoutLayout(workingEntry, jobSave, jobBg)

		jobWin.SetContent(jobCon)
		jobWin.Show()
	})

	quitfun.Resize(fyne.NewSize(200, 45))
	quitfun.Move(fyne.NewPos(0, 203))
	startJob.Resize(fyne.NewSize(200, 45))
	startJob.Move(fyne.NewPos(0, 153))
	changeBgImg.Resize(fyne.NewSize(200, 45))
	changeBgImg.Move(fyne.NewPos(0, 103))
	changeSize.Resize(fyne.NewSize(200, 45))
	changeSize.Move(fyne.NewPos(0, 53))
	clock.Move(fyne.NewPos(0, 3))
	clock.Resize(fyne.NewSize(200, 45))
	cont := container.NewWithoutLayout()
	cont.Objects = append(cont.Objects, clock)
	cont.Objects = append(cont.Objects, changeSize)
	cont.Objects = append(cont.Objects, changeBgImg)
	cont.Objects = append(cont.Objects, quitfun)
	cont.Objects = append(cont.Objects, startJob)
	cont.Objects = append(cont.Objects, bgimg)

	mWin.SetContent(cont)
	mWin.Resize(fyne.NewSize(float32(WidthData), float32(HeightData)))
	fmt.Println("all goes well")

	windowVisible := false

	go func() {
		for true {
			exactTime := strconv.Itoa(time.Now().Year()) + ":" + time.Now().Month().String() + ":" + strconv.Itoa(time.Now().Day()) + ":" + strconv.Itoa(time.Now().Hour()) + ":" + strconv.Itoa(time.Now().Minute()) + ":" + strconv.Itoa(time.Now().Second())
			fyne.Do(func() { clock.SetText(exactTime) })
			time.Sleep(time.Second)
		}
	}()

	go func() {
		http.HandleFunc("/", mhttp)
		http.ListenAndServe(":8080", nil)
	}()

	mWin.SetCloseIntercept(func() {
		mWin.Hide()
		windowVisible = false
	})

	go func() {
		for true {
			<-mhotkeyOpen.Keydown()
			fyne.Do(func() {
				if !windowVisible {
					mWin.Show()
					windowVisible = true
				} else {
					mWin.RequestFocus()
				}
			})
		}
	}()

	mApp.Run()
}
