func main() {
	ptime := prettyTimer.NewTimingStats()
	// Check if there is a config file argument, if there isnt give error and exit
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Not enough arguments provided\n")
		fmt.Println("Usage: firescrew [configfile]")
		fmt.Println("  -t, --template, t\tPrints the template config to stdout")
		fmt.Println("  -h, --help, h\t\tPrints this help message")
		fmt.Println("  -s, --serve, s\tStarts the web server, requires: [path] [addr]")
		return
	}

	switch os.Args[1] {
	case "-t", "--template", "t":
		// Dump template config to stdout
		printTemplateFile()
		return
	case "-h", "--help", "h":
		// Print help
		fmt.Println("Usage: firescrew [configfile]")
		fmt.Println("  -t, --template, t\tPrints the template config to stdout")
		fmt.Println("  -h, --help, h\t\tPrints this help message")
		fmt.Println("  -s, --serve, s\tStarts the web server, requires: [path] [addr]")
		fmt.Println("  -v, --version, v\tPrints the version")
		fmt.Println("  -update, --update, update\tUpdates firescrew to the latest version")
		return
	case "-s", "--serve", "s":
		// This requires 2 more params, a path to files and an addr in form :8080
		// Check if those params are provided if not give help message
		if len(os.Args) < 4 {
			fmt.Fprintf(os.Stderr, "Not enough arguments provided\n")
			fmt.Fprintf(os.Stderr, ("Usage: firescrew -s [path] [addr]\n"))
			return
		}

		// Pass the lowercase string setting to the serve package
		//fmt.Fprintf(os.Stdout, "globalConfig.WeekStartDay: %v\n", globalConfig.WeekStartDay)
		//firescrewServe.SetWeekStartDay(globalConfig.WeekStartDay)

		err := firescrewServe.Serve(os.Args[2], os.Args[3])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error starting server: %v\n", err)
			return
		}
		os.Exit(1)
	case "-v", "--version", "v":
		// Print version
		fmt.Println(Version)
		os.Exit(0)
	case "-update", "--update", "update":
		// Determine OS and ARCH
		osRelease := runtime.GOOS
		arch := runtime.GOARCH

		// Build URL
		e := tuna.SelfUpdate(fmt.Sprintf("https://github.com/8ff/firescrew/releases/download/latest/firescrew.%s.%s", osRelease, arch))
		if e != nil {
			fmt.Println(e)
			os.Exit(1)
		}

		fmt.Println("Updated!")
		os.Exit(0)
	}

	// Read the config file
	globalConfig = readConfig(os.Args[1])

	// Check if ffmpeg/ffprobe binaries are available
	_, err := CheckFFmpegAndFFprobe()
	if err != nil {
		Log("error", fmt.Sprintf("Unable to find ffmpeg/ffprobe binaries. Please install them: %s", err))
		os.Exit(2)
	}

	if globalConfig.LoStreamParamBypass.Width == 0 || globalConfig.LoStreamParamBypass.Height == 0 || globalConfig.LoStreamParamBypass.FPS == 0 {
		// Print HI/LO stream details
		hiResStreamInfo, err := getStreamInfo(globalConfig.HiResDeviceUrl)
		if err != nil {
			Log("error", fmt.Sprintf("Error getting stream info: ffprobe: %v", err))
			os.Exit(3)
		}

		if len(hiResStreamInfo.Streams) == 0 {
			Log("error", fmt.Sprintf("No HI res streams found at %s", globalConfig.HiResDeviceUrl))
			os.Exit(3)
		}

		// Find stream with codec_type: video
		streamIndex := -1
		for index, stream := range hiResStreamInfo.Streams {
			if stream.CodecType == "video" {
				streamIndex = index
				runtimeConfig.CodecName = stream.CodecName
				if globalConfig.Video.OnlyRemuxMp4 {
					if stream.CodecName != "h264" {
						Log("warning", fmt.Sprintf("OnlyRemuxMp4 is enabled but the stream codec is not h264 or h265. Your videos may not play in WebUI. Codec: %s", stream.CodecName))
					}
				}
				break
			}
		}

		if streamIndex == -1 {
			Log("error", fmt.Sprintf("No video stream found at %s", globalConfig.HiResDeviceUrl))
			os.Exit(3)
		}

		runtimeConfig.HiResStreamParams = StreamParams{
			Width:  hiResStreamInfo.Streams[streamIndex].Width,
			Height: hiResStreamInfo.Streams[streamIndex].Height,
			FPS:    hiResStreamInfo.Streams[streamIndex].RFrameRate,
		}
	} else {
		runtimeConfig.HiResStreamParams = globalConfig.HiStreamParamBypass
	}

	if globalConfig.LoStreamParamBypass.Width == 0 || globalConfig.LoStreamParamBypass.Height == 0 || globalConfig.LoStreamParamBypass.FPS == 0 {
		loResStreamInfo, err := getStreamInfo(globalConfig.DeviceUrl)
		if err != nil {
			Log("error", fmt.Sprintf("Error getting stream info: %v", err))
			os.Exit(3)
		}

		if len(loResStreamInfo.Streams) == 0 {
			Log("error", fmt.Sprintf("No LO res streams found at %s", globalConfig.DeviceUrl))
			os.Exit(3)
		}

		// Find stream with codec_type: video
		streamIndex := -1
		for index, stream := range loResStreamInfo.Streams {
			if stream.CodecType == "video" {
				streamIndex = index
				break
			}
		}

		if streamIndex == -1 {
			Log("error", fmt.Sprintf("No video stream found at %s", globalConfig.DeviceUrl))
			os.Exit(3)
		}

		runtimeConfig.LoResStreamParams = StreamParams{
			Width:  loResStreamInfo.Streams[streamIndex].Width,
			Height: loResStreamInfo.Streams[streamIndex].Height,
			FPS:    loResStreamInfo.Streams[streamIndex].RFrameRate,
		}
	} else {
		runtimeConfig.LoResStreamParams = globalConfig.LoStreamParamBypass
	}

	// Print stream info from runtimeConfig
	Log("info", "******************** STREAM INFO ********************")
	Log("info", fmt.Sprintf("Lo-Res Stream Resolution: %dx%d FPS: %.2f", runtimeConfig.LoResStreamParams.Width, runtimeConfig.LoResStreamParams.Height, runtimeConfig.LoResStreamParams.FPS))
	Log("info", fmt.Sprintf("Hi-Res Stream Resolution: %dx%d FPS: %.2f", runtimeConfig.HiResStreamParams.Width, runtimeConfig.HiResStreamParams.Height, runtimeConfig.HiResStreamParams.FPS))
	Log("info", "*****************************************************")

	// Define motion mutex
	runtimeConfig.MotionMutex = &sync.Mutex{}

	// Copy assets to local filesystem
	path := copyAssetsToTemp()
	// Start the object detector

	if globalConfig.Motion.OnnxModel != "" {
		var err error

		runtimeConfig.ObjectPredictClient, err = ob.Init(ob.Config{Model: "yolov8n", EnableCoreMl: globalConfig.Motion.OnnxEnableCoreMl})
		if err != nil {
			fmt.Println("[firescrew] Cannot init model:", err)
			return
		}
		defer runtimeConfig.ObjectPredictClient.Close() // Cleanup files

	} else {
		if globalConfig.Motion.NetworkObjectDetectServer == "" {
			globalConfig.Motion.NetworkObjectDetectServer = "127.0.0.1:8555"
			go startObjectDetector(path + "/" + globalConfig.Motion.EmbeddedObjectScript)
			// Set networkObjectDetectServer path to 127.0.0.1:8555
			// time.Sleep(10 * time.Second) // Give time to kill old instance if still running
			// Wait until tcp connection is works to globalConfig.Motion.NetworkObjectDetectServer
			Log("info", "Waiting for object detector to come up")
			if !runtimeConfig.modelReady {
				for {
					conn, err := net.DialTimeout("tcp", globalConfig.Motion.NetworkObjectDetectServer, 1*time.Second)
					if err != nil {
						Log("warning", fmt.Sprintf("Waiting for object detector to start: %v", err))
						time.Sleep(1 * time.Second)
					} else {
						conn.Close()
						break
					}
				}
			}
		} else {
			Log("info", fmt.Sprintf("Checking connection to: %s", globalConfig.Motion.NetworkObjectDetectServer))
			for {
				conn, err := net.DialTimeout("tcp", globalConfig.Motion.NetworkObjectDetectServer, 1*time.Second)
				if err != nil {
					Log("warning", fmt.Sprintf("Waiting for %s to respond: %v", globalConfig.Motion.NetworkObjectDetectServer, err))
					time.Sleep(1 * time.Second)
				} else {
					conn.Close()
					break
				}
			}
		}
	}

	stream = mjpeg.NewStream()
	if globalConfig.EnableOutputStream {
		Log("debug", "Start Webcam Stream.....")
		go startWebcamStream(stream)
	}

	// Define the last image
	imgLast := image.NewRGBA(image.Rect(0, 0, runtimeConfig.HiResStreamParams.Width, runtimeConfig.HiResStreamParams.Height))

	// Start HI Res prebuffering
	runtimeConfig.HiResControlChannel = make(chan RecordMsg)
	go func() {
		for {
			recordRTSPStream(globalConfig.HiResDeviceUrl, runtimeConfig.HiResControlChannel, time.Duration(globalConfig.Motion.PrebufferSeconds)*time.Second)
			// defer close(runtimeConfig.HiResControlChannel)
			time.Sleep(5 * time.Second)
			Log("warning", "Restarting HI RTSP feed")
		}
	}()

	frameChannel := make(chan FrameMsg)
	go func(frameChannel chan FrameMsg) {
		for {
			processRTSPFeed(globalConfig.DeviceUrl, frameChannel)
			// Log("warning", "EXITED")
			//*********** EXITS BELOW ***********//
			time.Sleep(5 * time.Second)
			Log("warning", "Restarting LO RTSP feed")
		}
	}(frameChannel)
	// go dumpRtspFrames(globalConfig.DeviceUrl, "/Volumes/RAMDisk/", 4) // 1 means mod every nTh frame
	// go readFramesFromRam(frameChannel, "/Volumes/RAMDisk/")

	for msg := range frameChannel {
		if msg.Error != "" {
			Log("error", msg.Error)
			continue
		}

		if msg.Frame != nil {
			ptime.Start() // DEBUG TIMER

			rgba, ok := msg.Frame.(*image.RGBA)
			if !ok {
				// Convert to RGBA if it's not already
				rgba = image.NewRGBA(msg.Frame.Bounds())
				draw.Draw(rgba, rgba.Bounds(), msg.Frame, msg.Frame.Bounds().Min, draw.Src)
			}

			// *** Handle all motion stuff here ***
			if runtimeConfig.MotionTriggered || (!runtimeConfig.MotionTriggered && CountChangedPixels(rgba, imgLast, uint8(30)) > int(globalConfig.PixelMotionAreaThreshold)) {

				// Original tracking check: If an event is active, immediately check for closeout
				if runtimeConfig.MotionTriggered && time.Since(runtimeConfig.MotionTriggeredLast) > time.Duration(globalConfig.Motion.EventGap)*time.Second {
					go endMotionEvent() // End the motion event asynchronously
				}

				// Only run this on every Nth frame
				if predictFrameCounter%everyNthFrame == 0 {
					if predictFrameCounter > 10000 {
						predictFrameCounter = 0
					}
					if msg.Frame != nil {
						var predict []Prediction
						var err error

						if globalConfig.Motion.OnnxModel == "" {
							predict, err = objectPredict(msg.Frame)
							if err != nil {
								Log("error", fmt.Sprintf("Error running objectPredict: %v", err))
								return
							}
							performDetectionOnObject(nil, rgba, predict)
						} else {
							timer := time.Now()
							objects, resizedImage, err := runtimeConfig.ObjectPredictClient.Predict(msg.Frame)
							if err != nil {
                                Log("error", fmt.Sprintf("Cannot predict: %v", err))
								return
							}

							took := time.Since(timer).Milliseconds()

							for _, object := range objects {
								pred := Prediction{
									Object:     object.ClassID,
									ClassName:  object.ClassName,
									Box:        []float32{object.X1, object.Y1, object.X2, object.Y2},
									Top:        int(object.Y1),
									Bottom:     int(object.Y2),
									Left:       int(object.X1),
									Right:      int(object.X2),
									Confidence: object.Confidence,
									Took:       float64(took),
								}
								predict = append(predict, pred)
							}
							performDetectionOnObject(rgba, resizedImage, predict)
						}

						calcInferenceStats(predict)

						// Guard the notifier block with your tracking boolean flag!
						// Only emit raw objects_predicted telemetry when printDebug is enabled in config
                        if globalConfig.PrintDebug && len(predict) > 0 && !runtimeConfig.ActiveEventDispatched {
	                       type Event struct {
		                      Type             string       `json:"type"`
		                      Timestamp        time.Time    `json:"timestamp"`
		                      EventID          string       `json:"event_id"`
		                      CameraName       string       `json:"camera_name"`
		                      PredictedObjects []Prediction `json:"predicted_objects"`
                            }
	                       eventRaw := Event{
		                      Type:             "objects_predicted",
		                      Timestamp:        time.Now(),
		                      EventID:          runtimeConfig.MotionVideo.ID,
		                      CameraName:       globalConfig.CameraName,
		                      PredictedObjects: predict,
	                       }
	                       eventJson, err := json.Marshal(eventRaw)
	                       if err != nil {
		                      Log("error", fmt.Sprintf("Error marshalling object_predicted event: %v", err))
		                      return
	                       }
	                       go eventHandler("objects_predicted", eventJson)
	                       runtimeConfig.ActiveEventDispatched = true
                        }
					}
				} // This bracket closed mod gate...

				// FIXED SITUATION: Moving it down here means it increments on every active frame loop!
				predictFrameCounter++
                
			} // Closes the main motion condition block

            // Move web output streaming back into production, after all EnableOutputStream controls it!
            if globalConfig.EnableOutputStream {
			 	streamImage(rgba, stream) // Stream the image to the web
			}

			// Thread-isolated deep memory byte copy prevents background clobbering
			if imgLast == nil || imgLast.Bounds() != rgba.Bounds() {
				imgLast = image.NewRGBA(rgba.Bounds())
			}
			copy(imgLast.Pix, rgba.Pix)

			ptime.Finish() // DEBUG TIMER
			// ptime.PrintStats() // DEBUG TIMER

			/* original code commented out
			   			if runtimeConfig.MotionTriggered || (!runtimeConfig.MotionTriggered && CountChangedPixels(rgba, imgLast, uint8(30)) > int(globalConfig.PixelMotionAreaThreshold)) { // Use short-circuit to bypass pixel count if event is already triggered, otherwise we may not be able to identify all objects if motion is triggered
			   				// If its been more than globalConfig.Motion.EventGap seconds since the last motion event, untrigger
			   				if runtimeConfig.MotionTriggered && time.Since(runtimeConfig.MotionTriggeredLast) > time.Duration(globalConfig.Motion.EventGap)*time.Second {
			   					go endMotionEvent() // End the motion event
			   				}

			   				// Only run this on every Nth frame
			   				if predictFrameCounter%everyNthFrame == 0 {
			   					if predictFrameCounter > 10000 {
			   						predictFrameCounter = 0
			   					}
			   					if msg.Frame != nil {

			   						var predict []Prediction
			   						var err error
			   						// If globalConfig.Motion.OnnxModel is blank run this
			   						// Send data to objectPredict
			   						if globalConfig.Motion.OnnxModel == "" {
			   							predict, err = objectPredict(msg.Frame)
			   							if err != nil {
			   								Log("error", fmt.Sprintf("Error running objectPredict: %v", err))
			   								return
			   							}
			   							performDetectionOnObject(nil, rgba, predict)
			   						} else {
			   							timer := time.Now()
			   							objects, resizedImage, err := runtimeConfig.ObjectPredictClient.Predict(msg.Frame)
			   							if err != nil {
			   								fmt.Println("Cannot predict:", err)
			   								return
			   							}

			   							// Detect took
			   							took := time.Since(timer).Milliseconds()

			   							for _, object := range objects {
			   								pred := Prediction{
			   									Object:     object.ClassID,
			   									ClassName:  object.ClassName,
			   									Box:        []float32{object.X1, object.Y1, object.X2, object.Y2},
			   									Top:        int(object.Y1),
			   									Bottom:     int(object.Y2),
			   									Left:       int(object.X1),
			   									Right:      int(object.X2),
			   									Confidence: object.Confidence,
			   									Took:       float64(took),
			   								}
			   								predict = append(predict, pred)
			   							}
			   							performDetectionOnObject(rgba, resizedImage, predict)
			   						}
			   						calcInferenceStats(predict) // Calculate inference stats

			   						// FIX THIS Its taking way too long to process
			   						// if len(predict) > 0 {
			   						// 	// Notify in realtime about detected objects
			   						// 	type Event struct {
			   						// 		Type             string       `json:"type"`
			   						// 		Timestamp        time.Time    `json:"timestamp"`
			   						// 		PredictedObjects []Prediction `json:"predicted_objects"`
			   						// 	}

			   						// 	eventRaw := Event{
			   						// 		Type:             "objects_predicted",
			   						// 		Timestamp:        time.Now(),
			   						// 		PredictedObjects: predict,
			   						// 	}
			   						// 	eventJson, err := json.Marshal(eventRaw)
			   						// 	if err != nil {
			   						// 		Log("error", fmt.Sprintf("Error marshalling object_predicted event: %v", err))
			   						// 		return
			   						// 	}
			   						// 	go eventHandler("objects_detected", eventJson)
			   						// }

			   						// if len(predict) > 0 {
			   						// 	fname := fmt.Sprintf("%d.jpg", predictFrameCounter)
			   						// 	saveJPEG(filepath.Join(globalConfig.Video.HiResPath, fname), rgba, 100)
			   						// }

			   					}

			   					predictFrameCounter++
			   				}
			   			}

			            // if globalConfig.EnableOutputStream {
			   			// 	streamImage(rgba, stream) // Stream the image to the web
			   			// }

			   			imgLast = rgba // Set the last image to the current image

			   			ptime.Finish() // DEBUG TIMER
			   			// ptime.PrintStats() // DEBUG TIMER
			*/
		}
	}
}
