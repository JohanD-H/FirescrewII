let baseVideoUrl = "/rec/";
let baseImageUrl = "/images/";
let imageGrid = document.getElementById('imageGrid');
let modal = document.getElementById('myModal');
let videoPlayer = document.getElementById('videoPlayer');
let span = document.getElementsByClassName("close")[0];

const colorGroups = [
    // Warm colors
    [
      { label: 'Red', color: 'hsla(0, 100%, 55%, 0.9)' },
      { label: 'Light Red', color: 'hsla(15, 100%, 55%, 0.9)' },
      { label: 'Orange', color: 'hsla(30, 100%, 55%, 0.9)' },
      { label: 'Gold', color: 'hsla(45, 100%, 55%, 0.9)' },
      { label: 'Gold', color: 'hsla(54, 100%, 63%, 0.9)' },
      { label: 'Yellow', color: 'hsla(60, 100%, 55%, 0.9)' },
    ],
    // Cool colors
    [
      { label: 'Light Yellow', color: 'hsla(75, 100%, 55%, 0.9)' },
      { label: 'Lime', color: 'hsla(90, 100%, 55%, 0.9)' },
      { label: 'Light Green', color: 'hsla(150, 100%, 55%, 0.9)' },
      { label: 'Cyan', color: 'hsla(180, 100%, 55%, 0.9)' },
    ],
    // Purples and pinks
    [
      { label: 'Purple', color: 'hsla(270, 100%, 55%, 0.9)' },
      { label: 'Lavender', color: 'hsla(285, 100%, 55%, 0.9)' },
      { label: 'Magenta', color: 'hsla(300, 100%, 55%, 0.(8))' },
      { label: 'Pink', color: 'hsla(330, 100%, 55%, 0.9)' },
    ],
  ];
  
  

// Focus on the prompt input
window.onload = function () {
    let input = document.getElementById('promptInput');
    input.focus();
    input.setSelectionRange(input.value.length, input.value.length);
}

// Get eventInfo object
let eventInfo = document.getElementById('eventInfo');


/////// Randomize the color groups ///////
colorGroups.forEach(group => {
    for (let i = group.length - 1; i > 0; i--) {
      const j = Math.floor(Math.random() * (i + 1));
      [group[i], group[j]] = [group[j], group[i]];
    }
  });
  

let eventColorMap = {};
let lastGroupIndex = -1;
let lastTwoGroupIndices = [-1, -1];


function getEventColor(eventId) {
    if (!eventColorMap[eventId]) {
        let groupIndex;
        const maxTries = 10; // Set the maximum number of attempts to find a group index
        let tries = 0;

        do {
            groupIndex = Math.floor(Math.random() * colorGroups.length);
            tries++;

            if (tries > maxTries) {
                groupIndex = (lastTwoGroupIndices[0] + 1) % colorGroups.length; // Fallback strategy if a group index is not found
                break;
            }
        } while (lastTwoGroupIndices.includes(groupIndex)); // Ensure different group from the last two

        // Shift the last group indices, making room for the newly selected group index
        lastTwoGroupIndices[0] = lastTwoGroupIndices[1];
        lastTwoGroupIndices[1] = groupIndex;

        const colorGroup = colorGroups[groupIndex];
        const colorIndex = Math.floor(Math.random() * colorGroup.length);
        eventColorMap[eventId] = { color: colorGroup[colorIndex].color, index: colorIndex };
    }
    return eventColorMap[eventId].color;
}

function getObjectIcon(objectType) {
    // Protects against "Bear", "bear ", or accidental null data
    if (!objectType) return 'fas fa-question';
    objectType = String(objectType).toLowerCase().trim();

    switch (objectType) {
        // --- 1. People & Animals (11 Classes) ---
        case 'person': return 'fas fa-user';
        case 'bicycle': return 'fas fa-bicycle';
        case 'car': return 'fas fa-car';
        case 'motorcycle': return 'fas fa-motorcycle';
        case 'airplane': return 'fas fa-plane';
        case 'bus': return 'fas fa-bus';
        case 'train': return 'fas fa-train';
        case 'truck': return 'fas fa-truck';
        case 'boat': return 'fas fa-ship';
        case 'traffic light':
        case 'trafic light': return 'fas fa-traffic-light';
        case 'stop sign': return 'fas fa-hand-paper';

        // --- 2. Animals (10 Classes) ---
        case 'bird': return 'fas fa-crow';
        case 'cat': return 'fas fa-cat';
        case 'dog': return 'fas fa-dog';
        case 'horse': return 'fas fa-horse';
        case 'sheep': return 'fas fa-cloud';
        case 'cow': return 'fas fa-paw';
        case 'elephant': return 'fas fa-paw';
        case 'bear': return 'fas fa-paw';
        case 'zebra': return 'fas fa-striped-bass';
        case 'giraffe': return 'fas fa-paw';

        // --- 3. Personal Items & Accessories (12 Classes) ---
        case 'backpack': return 'fas fa-briefcase';
        case 'umbrella': return 'fas fa-umbrella';
        case 'handbag': return 'fas fa-briefcase';
        case 'tie': return 'fas fa-user-tie';
        case 'suitcase': return 'fas fa-suitcase';
        case 'frisbee': return 'fas fa-compact-disc';
        case 'skis': return 'fas fa-skiing';
        case 'snowboard': return 'fas fa-snowboarding';
        case 'sports ball': return 'fas fa-football-ball';
        case 'kite': return 'fas fa-wind';
        case 'baseball bat': return 'fas fa-gavel';
        case 'baseball glove': return 'fas fa-mitten';

        // --- 4. Furniture & Home Layout (9 Classes) ---
        case 'skateboard': return 'fas fa-skating';
        case 'surfboard': return 'fas fa-swimming-pool';
        case 'tennis racket': return 'fas fa-table-tennis';
        case 'bottle': return 'fas fa-wine-bottle';
        case 'wine glass':
        case 'wine': return 'fas fa-glass-martini-alt';
        case 'cup': return 'fas fa-glass-whiskey';
        case 'fork':
        case 'knife':
        case 'spoon': return 'fas fa-utensils';
        case 'bowl': return 'fas fa-utensil-spoon';

        // --- 5. Food Items (10 Classes) ---
        case 'banana': return 'fas fa-lemon';
        case 'apple': return 'fas fa-apple-alt';
        case 'sandwich': return 'fas fa-bread-slice';
        case 'orange': return 'fas fa-lemon';
        case 'broccoli': return 'fas fa-tree';
        case 'carrot': return 'fas fa-seedling';
        case 'hot dog': return 'fas fa-bread-slice';
        case 'pizza': return 'fas fa-pizza-slice';
        case 'donut': return 'fas fa-cookie';
        case 'cake': return 'fas fa-birthday-cake';

        // --- 6. Indoor Furniture & Fixtures (7 Classes) ---
        case 'chair': return 'fas fa-chair';
        case 'couch':
        case 'sofa': return 'fas fa-couch';
        case 'potted plant': return 'fas fa-seedling';
        case 'bed': return 'fas fa-bed';
        case 'dining table': return 'fas fa-table';
        case 'toilet': return 'fas fa-toilet';

        // --- 7. Electronics & Media (7 Classes) ---
        case 'tv':
        case 'monitor': return 'fas fa-tv';
        case 'laptop': return 'fas fa-laptop';
        case 'mouse': return 'fas fa-mouse';
        case 'remote': return 'fas fa-gamepad';
        case 'keyboard': return 'fas fa-keyboard';
        case 'cell phone': return 'fas fa-mobile-alt';

        // --- 8. Kitchen Appliances (5 Classes) ---
        case 'microwave': return 'fas fa-blender';
        case 'oven': return 'fas fa-blender';
        case 'toaster': return 'fas fa-blender';
        case 'sink': return 'fas fa-faucet';
        case 'refrigerator': return 'fas fa-columns';

        // --- 9. Household Miscellaneous (9 Classes) ---
        case 'book': return 'fas fa-book';
        case 'clock': return 'fas fa-clock';
        case 'vase': return 'fas fa-prescription-bottle';
        case 'scissors': return 'fas fa-scissors';
        case 'teddy bear': return 'fas fa-paw';
        case 'hair drier': return 'fas fa-wind';
        case 'toothbrush': return 'fas fa-paint-brush';
        case 'bench': return 'fas fa-couch';
        case 'fire hydrant': return 'fas fa-fire-extinguisher';

        // Universal Fallback for any unknown types
        default: return 'fas fa-question';
    }
}

function createImageElement(snapshot, item) {
    let imgDiv = document.createElement('div');
    imgDiv.classList.add("image-wrapper");

    let img = document.createElement('img');
    img.src = baseImageUrl + snapshot;

    // Add a background color based on the event
    let color = getEventColor(item.ID);
    img.style.boxShadow = `0 0 5px 1px ${color}`;  // NEW: Set the box-shadow color here.

    imgDiv.appendChild(img);

    // If there are objects, add the icon
    if (item.Objects && item.Objects.length > 0) {
        item.Objects.forEach(object => {
            let icon = document.createElement('i');
            icon.className = getObjectIcon(object.Class);
            imgDiv.appendChild(icon);
        });
    }

    return imgDiv;
}

let tsPlayer = null;

function destroyTsPlayer() {
    if (tsPlayer) {
        try {
            tsPlayer.pause();
            tsPlayer.unload();
            tsPlayer.detachMediaElement();
            tsPlayer.destroy();
        } catch (err) {
            console.warn('Error cleaning up mpegts player:', err);
        }
        tsPlayer = null;
    }
}

function updateStatusBar(totalSnapshots, totalSeries) {
    let statusBar = document.getElementById('statusBar');
    if (!statusBar) {
        statusBar = document.createElement('div');
        statusBar.id = 'statusBar';
        const promptInput = document.getElementById('promptInput');
        promptInput.insertAdjacentElement('afterend', statusBar);
    }

    if (totalSnapshots === 0) {
        statusBar.innerHTML = '<span>No events found</span>';
        return;
    }

    const picLabel = totalSnapshots === 1 ? 'picture' : 'pictures';
    statusBar.innerHTML = `
        <span><i class="fas fa-images" style="color:#448aff; margin-right:5px;"></i><strong>${totalSnapshots}</strong> ${picLabel}</span>
        <span style="color:#555;">|</span>
        <span><i class="fas fa-layer-group" style="color:#dd7e11; margin-right:5px;"></i><strong>${totalSeries}</strong> series</span>
    `;
}

function showSnapshotView(videoFile, poster) {
    destroyTsPlayer();
    videoPlayer.pause();
    videoPlayer.removeAttribute('src');
    videoPlayer.load();
    videoPlayer.poster = poster;

    // Remove the "Show Snapshot" button while viewing the .jpg
    const snapBtn = eventInfo.querySelector('.infoLabelSnapshotBtn');
    if (snapBtn) snapBtn.remove();

    if (videoFile) {
        videoPlayer.style.cursor = 'pointer';
        videoPlayer.title = 'Click image to play video';
        videoPlayer.onclick = function () {
            videoPlayer.onclick = null;
            videoPlayer.style.cursor = 'default';
            videoPlayer.removeAttribute('title');
            startStreamPlayback(videoFile, poster);
        };
    } else {
        videoPlayer.style.cursor = 'default';
        videoPlayer.onclick = null;
    }
}

function startStreamPlayback(videoFile, poster) {
    if (!videoFile) return;

    const fullVideoUrl = baseVideoUrl + videoFile;
    const isTsStream = videoFile.toLowerCase().endsWith('.ts');

    // Add a "Show Snapshot (.jpg)" pill so the user can switch back anytime
    if (!eventInfo.querySelector('.infoLabelSnapshotBtn')) {
        const snapBtn = document.createElement('label');
        snapBtn.className = 'infoLabel infoLabelSnapshotBtn';
        snapBtn.innerHTML = '<i class="fas fa-image" style="margin-right:5px;"></i>Show Snapshot';
        snapBtn.addEventListener('click', () => showSnapshotView(videoFile, poster));

        // Insert right before the row break (so it stays on line 1 with ID, T, Cam)
        const rowBreak = eventInfo.querySelector('.infoRowBreak');
        if (rowBreak) {
            eventInfo.insertBefore(snapBtn, rowBreak);
        } else {
            eventInfo.appendChild(snapBtn);
        }
    }

    if (isTsStream) {
        if (typeof mpegts !== 'undefined' && mpegts.isSupported()) {
            tsPlayer = mpegts.createPlayer({
                type: 'mpegts',
                isLive: false,
                url: fullVideoUrl
            }, {
                enableWorker: true,
                lazyLoad: false
            });

            tsPlayer.attachMediaElement(videoPlayer);
            tsPlayer.load();
            tsPlayer.play().catch(err => {
                console.warn('Stream playback error:', err);
            });
        } else {
            console.warn('mpegts.js is not supported in this browser.');
        }
    } else {
        videoPlayer.src = fullVideoUrl;
        videoPlayer.play().catch(err => {
            console.warn('Playback error:', err);
        });
    }
}

function playVideo(videoFile, poster) {
    modal.style.display = "block";
    document.body.style.overflow = "hidden";
    showSnapshotView(videoFile, poster);
}

// Function to close the modal
function closeModal() {
    modal.style.display = "none";
    document.body.style.overflow = "";
    destroyTsPlayer();
    videoPlayer.pause();
    videoPlayer.currentTime = 0;
    videoPlayer.removeAttribute('src');
    videoPlayer.load();
    videoPlayer.onclick = null;
    const openMenu = document.querySelector('.download-menu');
    if (openMenu) openMenu.classList.remove('show');
}

function addInfoLabel(name, value, optClass) {
    let label = document.createElement('label');
    label.textContent = name + ': ' + value;
    label.classList.add("infoLabel");
    if (optClass) {
        label.classList.add(optClass);
    }
    eventInfo.appendChild(label);
}

function addPlainLabel(value, optClass) {
    let label = document.createElement('label');
    label.textContent = value;
    label.classList.add("infoLabel");
    if (optClass) {
        label.classList.add(optClass);
    }
    eventInfo.appendChild(label);
}

function formatDate(dateString) {
    // Create a new Date object
    let date = new Date(dateString);

    // Get the components of the date
    let day = String(date.getDate()).padStart(2, '0');
    let month = String(date.getMonth() + 1).padStart(2, '0'); // Months are 0-based, so add 1
    let year = String(date.getFullYear()).slice(2);
    let hours = String(date.getHours()).padStart(2, '0');
    let minutes = String(date.getMinutes()).padStart(2, '0');
    let seconds = String(date.getSeconds()).padStart(2, '0');

    // Format the date
    let formattedDate = `${day}/${month}/${year} ${hours}:${minutes}:${seconds}`;

    return formattedDate;
}

function triggerDownload(url, filename) {
    const a = document.createElement('a');
    a.href = url;
    a.download = filename || url.split('/').pop();
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
}

function attachEventIdDownloadMenu(imageUrl, videoUrl) {
    const idLabel = eventInfo.querySelector('.infoLabelEventID');
    if (!idLabel) return;

    // Remove any leftover menu from a previous modal open
    const existingMenu = document.querySelector('.download-menu');
    if (existingMenu) existingMenu.remove();

    // Add dropdown arrow indicator
    idLabel.innerHTML = `${idLabel.textContent} <i class="fas fa-caret-down" style="margin-left: 5px;"></i>`;

    const menu = document.createElement('div');
    menu.className = 'download-menu';

    // 1. Download Image (.jpg)
    const imgBtn = document.createElement('button');
    imgBtn.type = 'button';
    imgBtn.innerHTML = '<i class="fas fa-image"></i> Download Image (.jpg)';
    imgBtn.addEventListener('click', (e) => {
        e.stopPropagation();
        triggerDownload(imageUrl, imageUrl.split('/').pop());
        menu.classList.remove('show');
    });
    menu.appendChild(imgBtn);

    // 2. Download Video (.mp4 or raw .ts) when available
    if (videoUrl) {
        const ext = videoUrl.split('.').pop().toLowerCase();
        const labelText = ext === 'ts' ? 'Download Raw Stream (.ts)' : `Download Video (.${ext})`;

        const vidBtn = document.createElement('button');
        vidBtn.type = 'button';
        vidBtn.innerHTML = `<i class="fas fa-video"></i> ${labelText}`;
        vidBtn.addEventListener('click', (e) => {
            e.stopPropagation();
            triggerDownload(videoUrl, videoUrl.split('/').pop());
            menu.classList.remove('show');
        });
        menu.appendChild(vidBtn);
    }

    // Append to document.body (OUTSIDE the <label>!) so <label> doesn't forward clicks to the first button
    document.body.appendChild(menu);

    // Toggle and position menu right under the ID pill
    idLabel.addEventListener('click', (e) => {
        e.preventDefault();
        e.stopPropagation();
        const rect = idLabel.getBoundingClientRect();
        menu.style.position = 'fixed';
        menu.style.top = `${rect.bottom + 6}px`;
        menu.style.left = `${rect.left}px`;
        menu.style.zIndex = '99999';
        menu.classList.toggle('show');
    });
}

// Close dropdown if user clicks anywhere else in the modal
document.addEventListener('click', () => {
    const openMenu = document.querySelector('.download-menu.show');
    if (openMenu) openMenu.classList.remove('show');
});

function queryData() {
    let promptValue = document.getElementById('promptInput').value;
    // If promptValue == "" return
    if (promptValue == "") {
        return;
    }

    // Clear the image grid
    imageGrid.innerHTML = '';

    fetch('/api?prompt=' + encodeURIComponent(promptValue))
        .then(response => response.json())
        .then(data => {
            console.log('Received data:', data);

            if (data && data.data) {
                let totalSnapshots = 0;
                const uniqueSeriesIds = new Set();

                data.data.forEach(item => {
                    if (item.Snapshots && item.Snapshots.length > 0) {
                        uniqueSeriesIds.add(item.ID);
                        totalSnapshots += item.Snapshots.length;
                    }

                    item.Snapshots.forEach(snapshot => {
                        let imgDiv = document.createElement('div');
                        imgDiv.classList.add("image-wrapper");

                        let img = document.createElement('img');
                        img.src = baseImageUrl + snapshot;

                        let color = getEventColor(item.ID);
                        img.style.boxShadow = `0 0 6px 2px ${color}`;

                        imgDiv.appendChild(img);

                        let iconsDiv = document.createElement('div');
                        iconsDiv.classList.add('icons');

                        if (item.Objects && item.Objects.length > 0) {
                            let uniqueObjects = [];
                            item.Objects.forEach(object => {
                                if (!uniqueObjects.includes(object.Class)) {
                                    uniqueObjects.push(object.Class);
                                }
                            });

                            uniqueObjects.forEach(objectClass => {
                                let icon = document.createElement('i');
                                icon.className = getObjectIcon(objectClass);
                                icon.classList.add("objectIcon");
                                iconsDiv.appendChild(icon);
                            });
                        }

                        imgDiv.appendChild(iconsDiv);

                        img.addEventListener('click', function () {
                            const fullImageUrl = baseImageUrl + snapshot;
                            const fullVideoUrl = item.VideoFile ? baseVideoUrl + item.VideoFile : null;

                            eventInfo.innerHTML = '';

                            // --- Line 1: Event Metadata ---
                            addInfoLabel('ID', item.ID, "infoLabelEventID");
                            attachEventIdDownloadMenu(fullImageUrl, fullVideoUrl);

                            const newDate = formatDate(item.MotionStart);
                            addInfoLabel('T', newDate, "infoLabelTime");
                            addInfoLabel('Cam', item.CameraName, "infoLabelCameraName");

                            // --- Line 2: Detected Classes + Highest Confidence ---
                            if (item.Objects && item.Objects.length > 0) {
                                const rowBreak = document.createElement('div');
                                rowBreak.className = 'infoRowBreak';
                                eventInfo.appendChild(rowBreak);

                                const classConfidenceMap = {};
                                item.Objects.forEach(object => {
                                    const conf = typeof object.Confidence === 'number' ? object.Confidence : null;
                                    if (!(object.Class in classConfidenceMap) || (conf !== null && conf > classConfidenceMap[object.Class])) {
                                        classConfidenceMap[object.Class] = conf;
                                    }
                                });

                                Object.entries(classConfidenceMap).forEach(([objClass, conf]) => {
                                    if (conf !== null) {
                                        // Handles both 0.87 (float) and 87 (percentage) formats automatically
                                        const pct = conf <= 1 ? Math.round(conf * 100) : Math.round(conf);
                                        addPlainLabel(`${objClass} (${pct}%)`);
                                    } else {
                                        addPlainLabel(objClass);
                                    }
                                });
                            }

                            playVideo(item.VideoFile, fullImageUrl);
                        });

                        imageGrid.appendChild(imgDiv);
                    });
                });

                updateStatusBar(totalSnapshots, uniqueSeriesIds.size);
            } else {
                updateStatusBar(0, 0);
                console.error('Invalid data:', data);
            }
        })
        .catch(error => console.error('Error:', error));
}

promptInput.addEventListener('keydown', function (event) {
    if (event.key === "Enter") {
        event.preventDefault();
        queryData();
    }
});

// Every 30 seconds query the data
// setInterval(queryData, 15000);

// Function to close the modal
//function closeModal() {
//    modal.style.display = "none";
//    videoPlayer.pause();  // Pause the video
//    videoPlayer.currentTime = 0;  // Reset video time
//}

// When the user clicks on <span> (x), close the modal
span.onclick = function () {
    closeModal();
}

// When the user clicks anywhere outside of the modal, close it
window.onclick = function (event) {
    if (event.target == modal) {
        closeModal();
    }
}