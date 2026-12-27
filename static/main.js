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

let isLiveZonePreview = false;

function setLiveZonePreview(enabled) {
    const btn = document.getElementById('toggleLiveZoneBtn');
    const liveImg = document.getElementById('zoneLiveImg');
    const stage = document.querySelector('.canvas-stage');
    const badge = document.getElementById('canvasResolutionBadge');
    if (!btn || !liveImg || !stage) return;

    isLiveZonePreview = enabled;

    if (enabled) {
        btn.className = 'btn btn-primary';
        btn.innerHTML = '<i class="fas fa-video"></i> Live Stream Preview: ON';
        stage.classList.add('live-mode');
        liveImg.style.display = 'block';
        badge.textContent = 'Connecting live stream...';

        liveImg.onload = function () {
            if (liveImg.naturalWidth > 0 && liveImg.naturalHeight > 0) {
                zoneCanvas.width = liveImg.naturalWidth;
                zoneCanvas.height = liveImg.naturalHeight;
                badge.textContent = `Live Stream: ${zoneCanvas.width} × ${zoneCanvas.height}`;
                drawZoneCanvas();
            }
        };
        liveImg.onerror = function () {
            badge.textContent = 'Live stream unavailable (waiting for camera frames)';
            setLiveZonePreview(false);
        };
        liveImg.src = '/api/stream?t=' + Date.now();
    } else {
        btn.className = 'btn btn-secondary';
        btn.innerHTML = '<i class="fas fa-video"></i> Live Stream Preview: OFF';
        stage.classList.remove('live-mode');
        liveImg.style.display = 'none';
        liveImg.onload = null;
        liveImg.onerror = null;
        liveImg.removeAttribute('src'); // Immediately closes the MJPEG HTTP connection
        loadLiveFrameForZones();
    }
}

document.getElementById('toggleLiveZoneBtn').addEventListener('click', () => {
    setLiveZonePreview(!isLiveZonePreview);
});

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
        const anchor = document.querySelector('.top-bar') || document.getElementById('promptInput');
        anchor.insertAdjacentElement('afterend', statusBar);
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

// ============================================================================
// CONFIGURATION EDITOR & VISUAL IGNORE ZONE CANVAS
// ============================================================================

const COCO_CLASSES = [
    "person", "bicycle", "car", "motorcycle", "airplane", "bus", "train", "truck", "boat",
    "traffic light", "fire hydrant", "stop sign", "parking meter", "bench",
    "bird", "cat", "dog", "horse", "sheep", "cow", "elephant", "bear", "zebra", "giraffe",
    "backpack", "umbrella", "handbag", "tie", "suitcase",
    "frisbee", "skis", "snowboard", "sports ball", "kite", "baseball bat", "baseball glove",
    "skateboard", "surfboard", "tennis racket",
    "bottle", "wine glass", "cup", "fork", "knife", "spoon", "bowl",
    "banana", "apple", "sandwich", "orange", "broccoli", "carrot", "hot dog", "pizza", "donut", "cake",
    "chair", "couch", "potted plant", "bed", "dining table", "toilet",
    "tv", "laptop", "mouse", "remote", "keyboard", "cell phone",
    "microwave", "oven", "toaster", "sink", "refrigerator",
    "book", "clock", "vase", "scissors", "teddy bear", "hair drier", "toothbrush"
];

let activeConfig = {};
let selectedZoneIndex = -1;
let isDrawingZone = false;

const configModal = document.getElementById('configModal');
const zoneCanvas = document.getElementById('zoneCanvas');
const zoneCtx = zoneCanvas ? zoneCanvas.getContext('2d') : null;

function getNestedValue(obj, path) {
    return path.split('.').reduce((acc, part) => (acc && acc[part] !== undefined ? acc[part] : undefined), obj);
}

function setNestedValue(obj, path, value) {
    const parts = path.split('.');
    let cur = obj;
    for (let i = 0; i < parts.length - 1; i++) {
        if (!cur[parts[i]] || typeof cur[parts[i]] !== 'object') {
            cur[parts[i]] = {};
        }
        cur = cur[parts[i]];
    }
    cur[parts[parts.length - 1]] = value;
}

function setConfigStatus(text, type = 'ok') {
    const el = document.getElementById('configStatusMsg');
    el.textContent = text;
    el.className = `config-status ${type}`;
}

const CLASS_PRESETS = {
    security: ["person", "bicycle", "car", "motorcycle", "bus", "truck"],
    animals: ["bird", "cat", "dog", "horse", "bear"]
};

function renderActiveClasses() {
    const container = document.getElementById('activeClassChips');
    const countEl = document.getElementById('selectedClassCount');
    if (!container) return;

    const selected = (activeConfig.motion && Array.isArray(activeConfig.motion.lookForClasses))
        ? activeConfig.motion.lookForClasses
        : new Array();

    countEl.textContent = selected.length;
    container.innerHTML = '';

    if (selected.length === 0) {
        container.innerHTML = '<span style="color:#6e7681; font-size:0.82rem;">No classes selected (AI will not trigger events)</span>';
        return;
    }

    selected.forEach(cls => {
        const chip = document.createElement('span');
        chip.className = 'active-chip';
        chip.innerHTML = `<i class="${getObjectIcon(cls)}"></i> ${cls} <span class="remove-chip" title="Remove">&times;</span>`;
        chip.querySelector('.remove-chip').addEventListener('click', () => {
            activeConfig.motion.lookForClasses = activeConfig.motion.lookForClasses.filter(c => c !== cls);
            renderActiveClasses();
            document.getElementById('rawJsonEditor').value = JSON.stringify(activeConfig, null, 2);
            markConfigDirty();
        });
        container.appendChild(chip);
    });
}

function renderClassDropdown(filterText = '') {
    const dropdown = document.getElementById('classDropdownList');
    const selected = (activeConfig.motion && Array.isArray(activeConfig.motion.lookForClasses))
        ? activeConfig.motion.lookForClasses
        : new Array();

    const q = filterText.trim().toLowerCase();
    const matches = COCO_CLASSES.filter(cls => !selected.includes(cls) && (!q || cls.includes(q)));

    dropdown.innerHTML = '';
    if (matches.length === 0) {
        dropdown.innerHTML = '<div style="padding:8px 12px; color:#888; font-size:0.84rem;">No matching classes</div>';
    } else {
        matches.forEach(cls => {
            const row = document.createElement('div');
            row.className = 'class-dropdown-item';
            row.innerHTML = `<i class="${getObjectIcon(cls)}" style="width:16px;"></i> <span>${cls}</span>`;
            row.addEventListener('mousedown', (e) => {
                e.preventDefault(); // Prevent input blur before click registers
                if (!activeConfig.motion) activeConfig.motion = {};
                if (!Array.isArray(activeConfig.motion.lookForClasses)) activeConfig.motion.lookForClasses = new Array();
                activeConfig.motion.lookForClasses.push(cls);

                const searchInput = document.getElementById('classSearchInput');
                searchInput.value = '';
                renderActiveClasses();
                renderClassDropdown('');
                document.getElementById('rawJsonEditor').value = JSON.stringify(activeConfig, null, 2);
                markConfigDirty();
            });
            dropdown.appendChild(row);
        });
    }
    dropdown.style.display = 'block';
}

// Search input & preset button listeners
const classSearchEl = document.getElementById('classSearchInput');
if (classSearchEl) {
    classSearchEl.addEventListener('focus', () => renderClassDropdown(classSearchEl.value));
    classSearchEl.addEventListener('input', () => renderClassDropdown(classSearchEl.value));
    classSearchEl.addEventListener('blur', () => {
        setTimeout(() => { document.getElementById('classDropdownList').style.display = 'none'; }, 150);
    });
}

document.querySelectorAll('.preset-btns .btn-mini').forEach(btn => {
    btn.addEventListener('click', () => {
        if (!activeConfig.motion) activeConfig.motion = {};
        const current = Array.isArray(activeConfig.motion.lookForClasses) ? activeConfig.motion.lookForClasses : new Array();
        const preset = btn.dataset.preset;

        if (preset === 'clear') {
            activeConfig.motion.lookForClasses = new Array();
        } else if (CLASS_PRESETS[preset]) {
            activeConfig.motion.lookForClasses = Array.from(new Set([...current, ...CLASS_PRESETS[preset]]));
        }
        renderActiveClasses();
        document.getElementById('rawJsonEditor').value = JSON.stringify(activeConfig, null, 2);
        markConfigDirty();
    });
});

function populateFormFromConfig() {
    document.querySelectorAll('#configBody [data-path]').forEach(el => {
        const path = el.dataset.path;
        const val = getNestedValue(activeConfig, path);
        if (el.type === 'checkbox') {
            el.checked = Boolean(val);
        } else if (path === 'printDebug') {
            if (val === true) el.value = 'debug';
            else if (val === false || !val) el.value = 'error';
            else el.value = String(val).toLowerCase().trim();
        } else if (val !== undefined && val !== null) {
            el.value = val;
        } else {
            el.value = '';
        }
    });

    const mDir = getNestedValue(activeConfig, 'motion.onnxModelsDir') || '';
    const mName = getNestedValue(activeConfig, 'motion.onnxModel') || '';
    document.getElementById('onnxModelCombinedInput').value = mName
        ? (mDir ? `${mDir.replace(/\/+$/, '')}/${mName}.onnx` : `${mName}.onnx`)
        : '';

    renderActiveClasses();
    
    const m = activeConfig.motion || {};
    let backend = 'cpu';
    if (m.onnxEnableCuda) backend = 'cuda';
    else if (m.onnxEnableDirectML) backend = 'directml';
    else if (m.onnxEnableOpenVINO) backend = 'openvino';
    else if (m.onnxEnableCoreMl) backend = 'coreml';
    else if (m.onnxEnableWebGPU) backend = 'webgpu';
    document.getElementById('hwBackendSelect').value = backend;

    // Sync Raw JSON tab
    document.getElementById('rawJsonEditor').value = JSON.stringify(activeConfig, null, 2);

    renderZoneList();
    drawZoneCanvas();
}

function syncFormToConfig() {
    document.querySelectorAll('#configBody [data-path]').forEach(el => {
        const path = el.dataset.path;
        let val;
        if (el.type === 'checkbox') {
            val = el.checked;
        } else if (el.type === 'number'  || path === 'motion.onnxGPUDeviceID') {
            val = Number(el.value);
        } else if (el.type === 'number') {
            val = el.value === '' ? 0 : Number(el.value);
        } else {
            val = el.value;
        }
        setNestedValue(activeConfig, path, val);
    });

    const combined = document.getElementById('onnxModelCombinedInput').value.trim().replace(/\\/g, '/');
    if (combined) {
        const lastSlash = combined.lastIndexOf('/');
        const dirPart = lastSlash >= 0 ? combined.substring(0, lastSlash) : './models';
        const filePart = lastSlash >= 0 ? combined.substring(lastSlash + 1) : combined;
        setNestedValue(activeConfig, 'motion.onnxModelsDir', dirPart);
        setNestedValue(activeConfig, 'motion.onnxModel', filePart.replace(/\.onnx$/i, ''));
    } else {
        setNestedValue(activeConfig, 'motion.onnxModelsDir', '');
        setNestedValue(activeConfig, 'motion.onnxModel', '');
    }

    const backend = document.getElementById('hwBackendSelect').value;
    setNestedValue(activeConfig, 'motion.onnxEnableCuda', backend === 'cuda');
    setNestedValue(activeConfig, 'motion.onnxEnableDirectML', backend === 'directml');
    setNestedValue(activeConfig, 'motion.onnxEnableOpenVINO', backend === 'openvino');
    setNestedValue(activeConfig, 'motion.onnxEnableCoreMl', backend === 'coreml');
    setNestedValue(activeConfig, 'motion.onnxEnableWebGPU', backend === 'webgpu');

    document.getElementById('rawJsonEditor').value = JSON.stringify(activeConfig, null, 2);
}

// Listen for input changes on all bound fields
document.querySelectorAll('#configBody [data-path]').forEach(el => {
    el.addEventListener('change', () => {
        syncFormToConfig();
        markConfigDirty();
    });
});

document.getElementById('showEditorZonesChk').addEventListener('change', () => {
    drawZoneCanvas();
});

// Tab switching
document.querySelectorAll('.tab-btn').forEach(btn => {
    btn.addEventListener('click', () => {
        // If leaving Raw JSON tab, parse any manual edits first
        if (document.getElementById('tab-raw').classList.contains('active')) {
            try {
                activeConfig = JSON.parse(document.getElementById('rawJsonEditor').value);
                populateFormFromConfig();
            } catch (e) {
                setConfigStatus('Invalid JSON in Raw tab: ' + e.message, 'err');
                return;
            }
        }

        document.querySelectorAll('.tab-btn').forEach(b => b.classList.remove('active'));
        document.querySelectorAll('.tab-pane').forEach(p => p.classList.remove('active'));
        btn.classList.add('active');
        document.getElementById(btn.dataset.tab).classList.add('active');

        if (btn.dataset.tab === 'tab-zones') {
            loadLiveFrameForZones();
        } else if (btn.dataset.tab === 'tab-raw') {
            syncFormToConfig();
        }
    });
});

// ============================================================================
// IGNORE ZONE CANVAS LOGIC (Coordinates format: "Top,Bottom,Left,Right")
// ============================================================================

function parseZoneCoords(coordStr) {
    const parts = (coordStr || '0,0,0,0').split(',').map(n => parseInt(n.trim(), 10) || 0);
    return { top: parts[0], bottom: parts[1], left: parts[2], right: parts[3] };
}

function loadLiveFrameForZones() {
    const badge = document.getElementById('canvasResolutionBadge');
    badge.textContent = 'Loading frame...';

    zoneBgImage = new Image();
    zoneBgImage.onload = function () {
        zoneCanvas.width = zoneBgImage.naturalWidth || 640;
        zoneCanvas.height = zoneBgImage.naturalHeight || 480;
        badge.textContent = `Lo-Res Frame: ${zoneCanvas.width} × ${zoneCanvas.height}`;
        drawZoneCanvas();
    };
    zoneBgImage.onerror = function () {
        const w = getNestedValue(activeConfig, 'loStreamParamBypass.width') || 640;
        const h = getNestedValue(activeConfig, 'loStreamParamBypass.height') || 480;
        zoneCanvas.width = w;
        zoneCanvas.height = h;
        badge.textContent = `No Live Frame (Canvas: ${w} × ${h})`;
        drawZoneCanvas();
    };
    zoneBgImage.src = '/api/snapshot?t=' + Date.now();
}

let zoneAction = null; // null | 'draw' | 'move' | 'resize'
let activeHandle = null; // 'nw' | 'n' | 'ne' | 'e' | 'se' | 's' | 'sw' | 'w'
let dragStart = { x: 0, y: 0 };
let dragCurrent = { x: 0, y: 0 };
let initialZoneRect = null;
let zoneBgImage = new Image();

const HANDLE_SIZE = 8;

function getHandlesForRect(r) {
    const midX = Math.round((r.left + r.right) / 2);
    const midY = Math.round((r.top + r.bottom) / 2);
    return {
        nw: { x: r.left,  y: r.top,    cursor: 'nwse-resize' },
        n:  { x: midX,    y: r.top,    cursor: 'ns-resize' },
        ne: { x: r.right, y: r.top,    cursor: 'nesw-resize' },
        e:  { x: r.right, y: midY,     cursor: 'ew-resize' },
        se: { x: r.right, y: r.bottom, cursor: 'nwse-resize' },
        s:  { x: midX,    y: r.bottom, cursor: 'ns-resize' },
        sw: { x: r.left,  y: r.bottom, cursor: 'nesw-resize' },
        w:  { x: r.left,  y: midY,     cursor: 'ew-resize' }
    };
}

function hitTestHandle(pt, r) {
    const handles = getHandlesForRect(r);
    const hitRadius = HANDLE_SIZE + 2;
    for (const key of Object.keys(handles)) {
        const h = handles[key];
        if (Math.abs(pt.x - h.x) <= hitRadius && Math.abs(pt.y - h.y) <= hitRadius) {
            return { name: key, cursor: h.cursor };
        }
    }
    return null;
}

function hitTestBox(pt, zones) {
    // Search top-to-bottom (reverse order) so overlapping boxes select the topmost one
    for (let i = zones.length - 1; i >= 0; i--) {
        const r = parseZoneCoords(zones[i].coordinates);
        if (r.left === 0 && r.top === 0 && r.right === 0 && r.bottom === 0) continue;
        if (pt.x >= r.left && pt.x <= r.right && pt.y >= r.top && pt.y <= r.bottom) {
            return i;
        }
    }
    return -1;
}

function formatZoneCoords(r) {
    return `${Math.round(r.top)},${Math.round(r.bottom)},${Math.round(r.left)},${Math.round(r.right)}`;
}

function drawZoneCanvas() {
    if (!zoneCtx) return;
    zoneCtx.clearRect(0, 0, zoneCanvas.width, zoneCanvas.height);

    if (!isLiveZonePreview) {
        if (zoneBgImage.complete && zoneBgImage.naturalWidth > 0) {
            zoneCtx.drawImage(zoneBgImage, 0, 0, zoneCanvas.width, zoneCanvas.height);
        } else {
            zoneCtx.fillStyle = '#181818';
            zoneCtx.fillRect(0, 0, zoneCanvas.width, zoneCanvas.height);
        }
    }

    const showZonesChk = document.getElementById('showEditorZonesChk');
    const showZones = !showZonesChk || showZonesChk.checked;

    if (showZones) {
        const zones = activeConfig.ignoreAreasClasses || new Array();
        zones.forEach((z, idx) => {
            const r = parseZoneCoords(z.coordinates);
            if (r.left === 0 && r.top === 0 && r.right === 0 && r.bottom === 0) return;

            const isSelected = idx === selectedZoneIndex;
            zoneCtx.fillStyle = isSelected ? 'rgba(255, 152, 0, 0.35)' : 'rgba(244, 67, 54, 0.28)';
            zoneCtx.strokeStyle = isSelected ? '#ff9800' : '#ff3d00';
            zoneCtx.lineWidth = 2;

            zoneCtx.fillRect(r.left, r.top, r.right - r.left, r.bottom - r.top);
            zoneCtx.strokeRect(r.left, r.top, r.right - r.left, r.bottom - r.top);

            zoneCtx.fillStyle = '#fff';
            zoneCtx.font = 'bold 12px Arial';
            zoneCtx.fillText(z.name || `B${idx + 1}`, r.left + 5, r.top + 14);

            if (isSelected) {
                const handles = getHandlesForRect(r);
                const half = HANDLE_SIZE / 2;
                Object.values(handles).forEach(h => {
                    zoneCtx.fillStyle = '#ffffff';
                    zoneCtx.strokeStyle = '#ff9800';
                    zoneCtx.lineWidth = 1.5;
                    zoneCtx.fillRect(h.x - half, h.y - half, HANDLE_SIZE, HANDLE_SIZE);
                    zoneCtx.strokeRect(h.x - half, h.y - half, HANDLE_SIZE, HANDLE_SIZE);
                });
            }
        });
    }

    // Active drag preview when drawing a brand-new box
    if (zoneAction === 'draw') {
        const left = Math.min(dragStart.x, dragCurrent.x);
        const right = Math.max(dragStart.x, dragCurrent.x);
        const top = Math.min(dragStart.y, dragCurrent.y);
        const bottom = Math.max(dragStart.y, dragCurrent.y);

        zoneCtx.fillStyle = 'rgba(41, 121, 255, 0.3)';
        zoneCtx.strokeStyle = '#448aff';
        zoneCtx.lineWidth = 2;
        zoneCtx.setLineDash([5, 5]);
        zoneCtx.fillRect(left, top, right - left, bottom - top);
        zoneCtx.strokeRect(left, top, right - left, bottom - top);
        zoneCtx.setLineDash([]);
    }
}

if (zoneCanvas) {
    zoneCanvas.addEventListener('mousedown', (e) => {
        const pt = getCanvasCoords(e);
        const zones = activeConfig.ignoreAreasClasses || new Array();
        dragStart = pt;
        dragCurrent = { ...pt };

        // 1. Check if clicking a resize handle on the currently selected box
        if (selectedZoneIndex >= 0 && zones[selectedZoneIndex]) {
            const selRect = parseZoneCoords(zones[selectedZoneIndex].coordinates);
            const handle = hitTestHandle(pt, selRect);
            if (handle) {
                zoneAction = 'resize';
                activeHandle = handle.name;
                initialZoneRect = { ...selRect };
                return;
            }
        }

        // 2. Check if clicking inside an existing box (selects it & prepares to move)
        const hitIdx = hitTestBox(pt, zones);
        if (hitIdx >= 0) {
            selectedZoneIndex = hitIdx;
            zoneAction = 'move';
            initialZoneRect = parseZoneCoords(zones[hitIdx].coordinates);
            renderZoneList();
            drawZoneCanvas();
            return;
        }

        // 3. Otherwise, start drawing a new box on empty canvas space
        selectedZoneIndex = -1;
        zoneAction = 'draw';
        renderZoneList();
        drawZoneCanvas();
    });

    zoneCanvas.addEventListener('mousemove', (e) => {
        const pt = getCanvasCoords(e);
        const zones = activeConfig.ignoreAreasClasses || new Array();

        // Update hover cursor when idle
        if (!zoneAction) {
            if (selectedZoneIndex >= 0 && zones[selectedZoneIndex]) {
                const handle = hitTestHandle(pt, parseZoneCoords(zones[selectedZoneIndex].coordinates));
                if (handle) {
                    zoneCanvas.style.cursor = handle.cursor;
                    return;
                }
            }
            zoneCanvas.style.cursor = hitTestBox(pt, zones) >= 0 ? 'move' : 'crosshair';
            return;
        }

        dragCurrent = pt;
        const dx = pt.x - dragStart.x;
        const dy = pt.y - dragStart.y;

        if (zoneAction === 'move' && selectedZoneIndex >= 0 && initialZoneRect) {
            const w = initialZoneRect.right - initialZoneRect.left;
            const h = initialZoneRect.bottom - initialZoneRect.top;
            let newLeft = Math.max(0, Math.min(zoneCanvas.width - w, initialZoneRect.left + dx));
            let newTop = Math.max(0, Math.min(zoneCanvas.height - h, initialZoneRect.top + dy));

            zones[selectedZoneIndex].coordinates = formatZoneCoords({
                left: newLeft,
                top: newTop,
                right: newLeft + w,
                bottom: newTop + h
            });
            renderZoneList();
        } else if (zoneAction === 'resize' && selectedZoneIndex >= 0 && initialZoneRect) {
            let { left, top, right, bottom } = initialZoneRect;
            const minSize = 6;

            if (activeHandle.includes('w')) left = Math.max(0, Math.min(right - minSize, initialZoneRect.left + dx));
            if (activeHandle.includes('e')) right = Math.min(zoneCanvas.width, Math.max(left + minSize, initialZoneRect.right + dx));
            if (activeHandle.includes('n')) top = Math.max(0, Math.min(bottom - minSize, initialZoneRect.top + dy));
            if (activeHandle.includes('s')) bottom = Math.min(zoneCanvas.height, Math.max(top + minSize, initialZoneRect.bottom + dy));

            zones[selectedZoneIndex].coordinates = formatZoneCoords({ left, top, right, bottom });
            renderZoneList();
        }

        drawZoneCanvas();
    });

    window.addEventListener('mouseup', () => {
        if (!zoneAction) return;

        if (zoneAction === 'draw') {
            const left = Math.min(dragStart.x, dragCurrent.x);
            const right = Math.max(dragStart.x, dragCurrent.x);
            const top = Math.min(dragStart.y, dragCurrent.y);
            const bottom = Math.max(dragStart.y, dragCurrent.y);

            if ((right - left) >= 5 && (bottom - top) >= 5) {
                if (!Array.isArray(activeConfig.ignoreAreasClasses)) {
                    activeConfig.ignoreAreasClasses = new Array();
                }
                const nextNum = activeConfig.ignoreAreasClasses.length + 1;
                activeConfig.ignoreAreasClasses.push({
                    name: `B${nextNum}`,
                    class: new Array(),
                    coordinates: formatZoneCoords({ left, top, right, bottom })
                });
                selectedZoneIndex = activeConfig.ignoreAreasClasses.length - 1;
                renderZoneList();
            }
        }

        if (zoneAction === 'draw' || zoneAction === 'move' || zoneAction === 'resize') {
            document.getElementById('rawJsonEditor').value = JSON.stringify(activeConfig, null, 2);
            markConfigDirty();
        }

        zoneAction = null;
        activeHandle = null;
        initialZoneRect = null;
        drawZoneCanvas();
    });
}

function getCanvasCoords(evt) {
    const rect = zoneCanvas.getBoundingClientRect();
    const scaleX = zoneCanvas.width / rect.width;
    const scaleY = zoneCanvas.height / rect.height;
    return {
        x: Math.max(0, Math.min(zoneCanvas.width, Math.round((evt.clientX - rect.left) * scaleX))),
        y: Math.max(0, Math.min(zoneCanvas.height, Math.round((evt.clientY - rect.top) * scaleY)))
    };
}

function renderZoneList() {
    const listEl = document.getElementById('zoneList');
    const zones = activeConfig.ignoreAreasClasses || new Array();
    document.getElementById('zoneCount').textContent = zones.length;
    listEl.innerHTML = '';

    zones.forEach((zone, idx) => {
        const item = document.createElement('div');
        item.className = 'zone-item' + (idx === selectedZoneIndex ? ' selected' : '');

        const headerDiv = document.createElement('div');
        headerDiv.className = 'zone-item-header';

        const nameInput = document.createElement('input');
        nameInput.type = 'text';
        nameInput.className = 'zone-name-input';
        nameInput.value = zone.name || '';
        nameInput.placeholder = 'Zone Name';

        const coordsSpan = document.createElement('span');
        coordsSpan.className = 'zone-coords';
        coordsSpan.textContent = zone.coordinates;

        const delBtn = document.createElement('button');
        delBtn.type = 'button';
        delBtn.className = 'btn btn-danger';
        delBtn.style.padding = '3px 7px';
        delBtn.title = 'Delete Zone';
        delBtn.innerHTML = '<i class="fas fa-times"></i>';

        headerDiv.appendChild(nameInput);
        headerDiv.appendChild(coordsSpan);
        headerDiv.appendChild(delBtn);

        const classesInput = document.createElement('input');
        classesInput.type = 'text';
        classesInput.className = 'zone-classes-input';
        classesInput.value = Array.isArray(zone.class) ? zone.class.join(', ') : '';
        classesInput.placeholder = 'Classes (blank = ignore ALL, or: car, truck)';

        item.appendChild(headerDiv);
        item.appendChild(classesInput);

        item.addEventListener('click', () => {
            selectedZoneIndex = idx;
            renderZoneList();
            drawZoneCanvas();
        });

        nameInput.addEventListener('input', (e) => {
            e.stopPropagation();
            zone.name = e.target.value;
            drawZoneCanvas();
        });

        classesInput.addEventListener('change', (e) => {
            e.stopPropagation();
            zone.class = e.target.value.split(',').map(s => s.trim()).filter(Boolean);
        });

        delBtn.addEventListener('click', (e) => {
            e.stopPropagation();
            activeConfig.ignoreAreasClasses.splice(idx, 1);
            if (selectedZoneIndex >= activeConfig.ignoreAreasClasses.length) {
                selectedZoneIndex = -1;
            }
            renderZoneList();
            drawZoneCanvas();
        });

        listEl.appendChild(item);
    });
}

document.getElementById('refreshSnapshotBtn').addEventListener('click', loadLiveFrameForZones);
document.getElementById('clearZonesBtn').addEventListener('click', () => {
    activeConfig.ignoreAreasClasses = new Array();
    selectedZoneIndex = -1;
    renderZoneList();
    drawZoneCanvas();
});

// ============================================================================
// OPEN / SAVE / RESTART HANDLERS
// ============================================================================

document.getElementById('openSettingsBtn').addEventListener('click', () => {
    setConfigStatus('Loading...', 'ok');
    configModal.style.display = 'block';
    document.body.style.overflow = 'hidden';

    fetch('/api/config')
        .then(res => res.json())
        .then(data => {
            if (data.success === false) {
                setConfigStatus(data.error, 'err');
                return;
            }
            activeConfig = data;
            hasUnsavedChanges = false;
            populateFormFromConfig();
            setConfigStatus('Loaded', 'ok');
            if (document.getElementById('tab-zones').classList.contains('active')) {
                loadLiveFrameForZones();
            }
        })
        .catch(err => setConfigStatus('Failed to load config: ' + err, 'err'));
});

document.getElementById('closeConfigBtn').addEventListener('click', () => {
    configModal.style.display = 'none';
    document.body.style.overflow = '';
    if (isLiveZonePreview) setLiveZonePreview(false);
});

document.getElementById('saveConfigBtn').addEventListener('click', () => {
    if (document.getElementById('tab-raw').classList.contains('active')) {
        try {
            activeConfig = JSON.parse(document.getElementById('rawJsonEditor').value);
        } catch (e) {
            setConfigStatus('Invalid JSON: ' + e.message, 'err');
            return;
        }
    } else {
        syncFormToConfig();
    }

    setConfigStatus('Saving...', 'ok');
    fetch('/api/config', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(activeConfig)
    })
        .then(res => res.json())
        .then(res => {
            if (!res.success) {
                setConfigStatus(res.error || 'Save failed', 'err');
                return;
            } else {
              hasUnsavedChanges = false;
            }
            if (res.restartRequired) {
                setConfigStatus('Saved! Stream/AI changes require a restart.', 'warn');
                document.getElementById('restartServerBtn').style.display = 'inline-flex';
            } else {
                setConfigStatus('Saved & hot-reloaded!', 'ok');
            }
        })
        .catch(err => setConfigStatus('Error saving: ' + err, 'err'));
});

document.getElementById('restartServerBtn').addEventListener('click', () => {
    if (!confirm('Restart Firescrew now? Active recordings will briefly pause while streams reconnect.')) {
        return;
    }
    setConfigStatus('Restarting server...', 'warn');
    fetch('/api/restart', { method: 'POST' })
        .then(() => {
            setTimeout(() => location.reload(), 2500);
        })
        .catch(() => {
            setTimeout(() => location.reload(), 2500);
        });
});

document.getElementById('shutdownServerBtn').addEventListener('click', () => {
    if (!confirm('Shut down Firescrew completely? Recording and detection will stop until you start it again manually.')) {
        return;
    }
    setConfigStatus('Shutting down server...', 'err');
    fetch('/api/shutdown', { method: 'POST' })
        .then(() => {
            setConfigStatus('Server stopped. You can close this tab.', 'err');
            document.getElementById('shutdownServerBtn').disabled = true;
            document.getElementById('restartServerBtn').disabled = true;
            document.getElementById('saveConfigBtn').disabled = true;
        })
        .catch(() => {
            setConfigStatus('Server stopped.', 'err');
        });
});

let hasUnsavedChanges = false;

function markConfigDirty() {
    hasUnsavedChanges = true;
    setConfigStatus('Unsaved changes — click Save Changes', 'warn');
}

// ============================================================================
// LIVE CONSOLE LOG VIEWER
// ============================================================================

let logPollTimer = null;
let cachedLogEntries = new Array();

function renderLogs() {
    const viewer = document.getElementById('logViewer');
    if (!viewer) return;

    const filterLevel = document.getElementById('logLevelFilter').value;
    const autoScroll = document.getElementById('logAutoScrollChk').checked;

    const filtered = filterLevel === 'ALL'
        ? cachedLogEntries
        : cachedLogEntries.filter(entry => entry.level === filterLevel);

    viewer.innerHTML = '';
    if (filtered.length === 0) {
        viewer.innerHTML = '<div style="color:#777;">No log entries to display.</div>';
        return;
    }

    const fragment = document.createDocumentFragment();
    filtered.forEach(entry => {
        const line = document.createElement('div');
        line.className = `log-line log-${entry.level}`;
        line.textContent = `${entry.timestamp} [${entry.level}] ${entry.message}`;
        fragment.appendChild(line);
    });
    viewer.appendChild(fragment);

    if (autoScroll) {
        viewer.scrollTop = viewer.scrollHeight;
    }
}

function fetchLogs() {
    fetch('/api/logs')
        .then(res => res.json())
        .then(data => {
            if (data && data.success) {
                cachedLogEntries = data.logs || new Array();
                renderLogs();
            }
        })
        .catch(err => console.warn('Failed to fetch logs:', err));
}

function startLogPolling() {
    stopLogPolling();
    fetchLogs();
    if (document.getElementById('logAutoUpdateChk').checked) {
        logPollTimer = setInterval(() => {
            const modalOpen = configModal.style.display === 'block';
            const logTabActive = document.getElementById('tab-logs').classList.contains('active');
            if (modalOpen && logTabActive) {
                fetchLogs();
            }
        }, 2000);
    }
}

function stopLogPolling() {
    if (logPollTimer) {
        clearInterval(logPollTimer);
        logPollTimer = null;
    }
}

document.getElementById('refreshLogsBtn').addEventListener('click', fetchLogs);

document.getElementById('downloadLogsBtn').addEventListener('click', () => {
    triggerDownload('/api/logs?download=1', 'firescrew.log');
});

document.getElementById('clearLogsBtn').addEventListener('click', () => {
    fetch('/api/logs', { method: 'DELETE' })
        .then(() => {
            cachedLogEntries = new Array();
            renderLogs();
        })
        .catch(err => console.warn('Failed to clear logs:', err));
});

document.getElementById('logAutoUpdateChk').addEventListener('change', (e) => {
    if (e.target.checked) {
        startLogPolling();
    } else {
        stopLogPolling();
    }
});

document.getElementById('logAutoScrollChk').addEventListener('change', () => {
    if (document.getElementById('logAutoScrollChk').checked) {
        const viewer = document.getElementById('logViewer');
        viewer.scrollTop = viewer.scrollHeight;
    }
});

document.getElementById('logLevelFilter').addEventListener('change', renderLogs);

// Trigger initial log fetch whenever the Logs tab is selected
document.querySelectorAll('.tab-btn').forEach(btn => {
    btn.addEventListener('click', () => {
        if (btn.dataset.tab === 'tab-logs') {
            startLogPolling();
        } else {
            stopLogPolling();
        }

        if (btn.dataset.tab !== 'tab-zones' && isLiveZonePreview) {
            setLiveZonePreview(false);
        }
    });
});

// Listen for input changes on all bound fields
document.querySelectorAll('#configBody [data-path]').forEach(el => {
    el.addEventListener('change', () => {
        syncFormToConfig();
        markConfigDirty();
    });
});

document.getElementById('rawJsonEditor').addEventListener('input', markConfigDirty);

// ============================================================================
// SERVER FILE & FOLDER BROWSER (Models Directory & ONNX Model)
// ============================================================================

let fsBrowserMode = 'dir'; // 'dir' | 'file' | 'script'
let fsTargetInputId = null;
let fsParentPath = '';

function openFsBrowser(mode, targetInputId, titleText) {
    fsBrowserMode = mode;
    fsTargetInputId = targetInputId;

    const modalEl = document.getElementById('fsBrowserModal');
    const titleEl = document.getElementById('fsBrowserTitle');
    const selectDirBtn = document.getElementById('fsSelectDirBtn');
    const targetInput = document.getElementById(targetInputId);

    titleEl.textContent = titleText || (mode === 'dir' ? 'Select Folder' : 'Select File');
    selectDirBtn.style.display = mode === 'dir' ? 'inline-flex' : 'none';
    modalEl.style.display = 'block';

    let startPath = targetInput ? targetInput.value.trim() : '';
    if (!startPath && targetInputId === 'purgeTargetFolderInput') {
        startPath = getNestedValue(activeConfig, 'video.hiResPath') || '.';
    }
    loadFsDirectory(startPath || '.');
}

function applyFsSelection(chosenPath) {
    const targetInput = document.getElementById(fsTargetInputId);
    if (!targetInput) return;

    let finalPath = chosenPath;
    // Normalize .ps1 / .sh to .xx so saved config works on both Windows and Linux/macOS
    if (fsBrowserMode === 'script') {
        finalPath = finalPath.replace(/\.(ps1|sh)$/i, '.xx');
    }

    targetInput.value = finalPath;
    syncFormToConfig();
    markConfigDirty();
    document.getElementById('fsBrowserModal').style.display = 'none';
}

function loadFsDirectory(targetPath) {
    const listEl = document.getElementById('fsEntryList');
    listEl.innerHTML = '<div style="padding:8px; color:#888;">Loading...</div>';

    fetch(`/api/browse?mode=${fsBrowserMode}&path=${encodeURIComponent(targetPath)}`)
        .then(res => res.json())
        .then(data => {
            if (!data.success) {
                listEl.innerHTML = `<div style="padding:8px; color:#ef5350;">${data.error}</div>`;
                return;
            }
            document.getElementById('fsCurrentPath').value = data.current;
            fsParentPath = data.parent;
            listEl.innerHTML = '';

            const items = data.items || new Array();
            if (items.length === 0) {
                listEl.innerHTML = '<div style="padding:8px; color:#888;">No matching folders or files here.</div>';
                return;
            }

            items.forEach(item => {
                const row = document.createElement('div');
                row.className = 'fs-row';
                const icon = item.isDir ? 'fas fa-folder' : (fsBrowserMode === 'script' ? 'fas fa-terminal' : 'fas fa-cube');
                const color = item.isDir ? '#ffb74d' : '#64b5f6';
                row.innerHTML = `<i class="${icon}" style="color:${color}; width:16px;"></i> <span>${item.name}</span>`;

                row.addEventListener('click', () => {
                    if (item.isDir) {
                        loadFsDirectory(item.path);
                    } else {
                        applyFsSelection(item.path);
                    }
                });

                listEl.appendChild(row);
            });
        })
        .catch(err => {
            listEl.innerHTML = `<div style="padding:8px; color:#ef5350;">Browse error: ${err}</div>`;
        });
}

// Wire all .browse-btn buttons in one loop
document.querySelectorAll('.browse-btn').forEach(btn => {
    btn.addEventListener('click', () => {
        openFsBrowser(btn.dataset.mode, btn.dataset.target, btn.dataset.title);
    });
});

document.getElementById('fsUpBtn').addEventListener('click', () => {
    if (fsParentPath) loadFsDirectory(fsParentPath);
});

document.getElementById('fsSelectDirBtn').addEventListener('click', () => {
    applyFsSelection(document.getElementById('fsCurrentPath').value);
});

document.getElementById('closeFsBrowserBtn').addEventListener('click', () => {
    document.getElementById('fsBrowserModal').style.display = 'none';
});

document.getElementById('hwBackendSelect').addEventListener('change', () => {
    syncFormToConfig();
    markConfigDirty();
});
