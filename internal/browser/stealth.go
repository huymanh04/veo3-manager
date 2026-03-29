package browser

import (
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// NewStealthPage creates a page with full anti-detection (GPM/GoLogin level).
// KHÔNG dùng go-rod/stealth vì library đó đã bị Google fingerprint.
// Chỉ dùng antiDetectFull qua EvalOnNewDocument — inject TRƯỚC mọi script trên trang.
func NewStealthPage(b *rod.Browser, url string) (*rod.Page, error) {
	// Tạo page mới KHÔNG qua stealth.Page() — tránh double-patch bị detect
	page, err := b.Page(proto.TargetCreateTarget{})
	if err != nil {
		return nil, err
	}

	// Inject antiDetect TRƯỚC khi navigate (chạy trước mọi JS trên trang, kể cả iframe)
	_, err = page.EvalOnNewDocument(antiDetectFull)
	if err != nil {
		return nil, err
	}

	if url != "" {
		if err := page.Navigate(url); err != nil {
			return nil, err
		}
		page.MustWaitLoad()
	}

	return page, nil
}

// NewCleanPage tạo page KHÔNG dùng go-rod/stealth (tránh các patch cũ bị detect).
// Chỉ inject antiDetectFull qua EvalOnNewDocument.
func NewCleanPage(b *rod.Browser, url string) (*rod.Page, error) {
	page, err := b.Page(proto.TargetCreateTarget{})
	if err != nil {
		return nil, err
	}

	// Inject antiDetect TRƯỚC khi navigate
	_, err = page.EvalOnNewDocument(antiDetectFull)
	if err != nil {
		return nil, err
	}

	if url != "" {
		if err := page.Navigate(url); err != nil {
			return nil, err
		}
		page.MustWaitLoad()
	}

	return page, nil
}

// ApplyStealth injects anti-detect vào page đã tồn tại.
func ApplyStealth(page *rod.Page) error {
	_, err := page.Eval(antiDetectFull)
	return err
}

// antiDetectFull — full anti-detect script level GPM/GoLogin.
// Override mọi thứ mà bot detector check.
const antiDetectFull = `() => {
	// ═══════════════════════════════════════
	// 0. XÓA CDC_ VARIABLES (go-rod fingerprint)
	// ═══════════════════════════════════════
	// go-rod inject cdc_//$cdc_ prefixed variables — Google detect pattern này
	try {
		for (const key of Object.keys(document)) {
			if (key.startsWith('cdc_') || key.startsWith('$cdc_')) {
				delete document[key];
			}
		}
		// Cũng xóa trên window
		for (const key of Object.keys(window)) {
			if (key.startsWith('cdc_') || key.startsWith('$cdc_')) {
				delete window[key];
			}
		}
	} catch(e) {}

	// ═══════════════════════════════════════
	// 1. NAVIGATOR OVERRIDES
	// ═══════════════════════════════════════

	// webdriver = undefined (không phải false, phải undefined giống Chrome thật)
	Object.defineProperty(navigator, 'webdriver', { get: () => undefined });
	// Xóa luôn khỏi prototype
	delete Object.getPrototypeOf(navigator).webdriver;

	// plugins — giả lập đúng 5 plugins như Chrome thật
	const fakePlugins = {
		0: { name: 'PDF Viewer', filename: 'internal-pdf-viewer', description: 'Portable Document Format', length: 1, 0: { type: 'application/pdf', suffixes: 'pdf', description: 'Portable Document Format' } },
		1: { name: 'Chrome PDF Viewer', filename: 'internal-pdf-viewer', description: '', length: 1, 0: { type: 'application/pdf', suffixes: 'pdf', description: '' } },
		2: { name: 'Chromium PDF Viewer', filename: 'internal-pdf-viewer', description: '', length: 1, 0: { type: 'application/pdf', suffixes: 'pdf', description: '' } },
		3: { name: 'Microsoft Edge PDF Viewer', filename: 'internal-pdf-viewer', description: '', length: 1, 0: { type: 'application/pdf', suffixes: 'pdf', description: '' } },
		4: { name: 'WebKit built-in PDF', filename: 'internal-pdf-viewer', description: '', length: 1, 0: { type: 'application/pdf', suffixes: 'pdf', description: '' } },
		length: 5,
		item: function(i) { return this[i] || null; },
		namedItem: function(name) { for (let i = 0; i < this.length; i++) { if (this[i].name === name) return this[i]; } return null; },
		refresh: function() {},
		[Symbol.iterator]: function*() { for (let i = 0; i < this.length; i++) yield this[i]; },
	};
	Object.defineProperty(navigator, 'plugins', { get: () => fakePlugins });

	// mimeTypes
	const fakeMimeTypes = {
		0: { type: 'application/pdf', suffixes: 'pdf', description: 'Portable Document Format', enabledPlugin: fakePlugins[0] },
		length: 1,
		item: function(i) { return this[i] || null; },
		namedItem: function(name) { return this[0] && this[0].type === name ? this[0] : null; },
		[Symbol.iterator]: function*() { for (let i = 0; i < this.length; i++) yield this[i]; },
	};
	Object.defineProperty(navigator, 'mimeTypes', { get: () => fakeMimeTypes });

	// languages
	Object.defineProperty(navigator, 'languages', { get: () => ['vi-VN', 'vi', 'en-US', 'en'] });
	Object.defineProperty(navigator, 'language', { get: () => 'vi-VN' });

	// platform
	Object.defineProperty(navigator, 'platform', { get: () => 'Win32' });

	// hardwareConcurrency — random giữa 4-16
	Object.defineProperty(navigator, 'hardwareConcurrency', { get: () => 8 });

	// deviceMemory
	Object.defineProperty(navigator, 'deviceMemory', { get: () => 8 });

	// maxTouchPoints — desktop = 0
	Object.defineProperty(navigator, 'maxTouchPoints', { get: () => 0 });

	// connection
	Object.defineProperty(navigator, 'connection', {
		get: () => ({ effectiveType: '4g', rtt: 50, downlink: 10, saveData: false })
	});

	// vendor
	Object.defineProperty(navigator, 'vendor', { get: () => 'Google Inc.' });

	// ═══════════════════════════════════════
	// 2. CHROME OBJECT
	// ═══════════════════════════════════════
	if (!window.chrome) window.chrome = {};
	window.chrome.app = { isInstalled: false, InstallState: { DISABLED: 'disabled', INSTALLED: 'installed', NOT_INSTALLED: 'not_installed' }, RunningState: { CANNOT_RUN: 'cannot_run', READY_TO_RUN: 'ready_to_run', RUNNING: 'running' } };
	window.chrome.runtime = {
		OnInstalledReason: { CHROME_UPDATE: 'chrome_update', INSTALL: 'install', SHARED_MODULE_UPDATE: 'shared_module_update', UPDATE: 'update' },
		OnRestartRequiredReason: { APP_UPDATE: 'app_update', OS_UPDATE: 'os_update', PERIODIC: 'periodic' },
		PlatformArch: { ARM: 'arm', ARM64: 'arm64', MIPS: 'mips', MIPS64: 'mips64', X86_32: 'x86-32', X86_64: 'x86-64' },
		PlatformNaclArch: { ARM: 'arm', MIPS: 'mips', MIPS64: 'mips64', X86_32: 'x86-32', X86_64: 'x86-64' },
		PlatformOs: { ANDROID: 'android', CROS: 'cros', FUCHSIA: 'fuchsia', LINUX: 'linux', MAC: 'mac', OPENBSD: 'openbsd', WIN: 'win' },
		RequestUpdateCheckStatus: { NO_UPDATE: 'no_update', THROTTLED: 'throttled', UPDATE_AVAILABLE: 'update_available' },
		connect: function() { return { onMessage: { addListener: function() {} }, postMessage: function() {}, disconnect: function() {} }; },
		sendMessage: function() {},
		id: undefined,
	};
	window.chrome.csi = function() { return { startE: Date.now(), onloadT: Date.now() + 100, pageT: Date.now() + 200, tran: 15 }; };
	window.chrome.loadTimes = function() { return { commitLoadTime: Date.now() / 1000, connectionInfo: 'h2', finishDocumentLoadTime: Date.now() / 1000 + 0.1, finishLoadTime: Date.now() / 1000 + 0.2, firstPaintAfterLoadTime: 0, firstPaintTime: Date.now() / 1000 + 0.05, navigationType: 'Other', npnNegotiatedProtocol: 'h2', requestTime: Date.now() / 1000 - 0.5, startLoadTime: Date.now() / 1000 - 0.5, wasAlternateProtocolAvailable: false, wasFetchedViaSpdy: true, wasNpnNegotiated: true }; };

	// ═══════════════════════════════════════
	// 3. PERMISSIONS API
	// ═══════════════════════════════════════
	if (navigator.permissions) {
		const origQuery = navigator.permissions.query.bind(navigator.permissions);
		navigator.permissions.query = (params) => {
			if (params.name === 'notifications') return Promise.resolve({ state: Notification.permission, onchange: null });
			return origQuery(params).catch(() => ({ state: 'prompt', onchange: null }));
		};
	}

	// ═══════════════════════════════════════
	// 4. WEBGL FINGERPRINT
	// ═══════════════════════════════════════
	// WebGL vendor/renderer — phải match platform (Win32)
	// Intel Iris OpenGL Engine = macOS, sẽ bị detect trên Windows!
	// Dùng GPU phổ biến trên Windows
	const glVendor = 'Google Inc. (Intel)';
	const glRenderer = 'ANGLE (Intel, Intel(R) UHD Graphics 630 Direct3D11 vs_5_0 ps_5_0, D3D11)';

	const origGetParam = WebGLRenderingContext.prototype.getParameter;
	WebGLRenderingContext.prototype.getParameter = function(param) {
		if (param === 37445) return glVendor;
		if (param === 37446) return glRenderer;
		return origGetParam.apply(this, arguments);
	};
	if (typeof WebGL2RenderingContext !== 'undefined') {
		const origGetParam2 = WebGL2RenderingContext.prototype.getParameter;
		WebGL2RenderingContext.prototype.getParameter = function(param) {
			if (param === 37445) return glVendor;
			if (param === 37446) return glRenderer;
			return origGetParam2.apply(this, arguments);
		};
	}

	// ═══════════════════════════════════════
	// 5. CANVAS FINGERPRINT NOISE
	// ═══════════════════════════════════════
	const origToBlob = HTMLCanvasElement.prototype.toBlob;
	const origToDataURL = HTMLCanvasElement.prototype.toDataURL;
	const origGetImageData = CanvasRenderingContext2D.prototype.getImageData;

	// Tạo noise cố định per-canvas (dùng seed) — tránh bị detect vì 2 lần gọi ra kết quả khác nhau
	const canvasNoiseMap = new WeakMap();
	const getCanvasNoise = (canvas) => {
		if (canvasNoiseMap.has(canvas)) return canvasNoiseMap.get(canvas);
		// Seed cố định cho mỗi canvas instance
		const seed = Math.random() * 0.01 - 0.005;
		canvasNoiseMap.set(canvas, seed);
		return seed;
	};

	HTMLCanvasElement.prototype.toBlob = function() {
		const noise = getCanvasNoise(this);
		try {
			const ctx = this.getContext('2d');
			if (ctx && this.width > 0 && this.height > 0) {
				const imageData = origGetImageData.call(ctx, 0, 0, this.width, this.height);
				const n = Math.floor(noise * 255);
				for (let i = 0; i < imageData.data.length; i += 4) {
					imageData.data[i] = (imageData.data[i] + n) & 0xff;
				}
				ctx.putImageData(imageData, 0, 0);
			}
		} catch(e) {}
		return origToBlob.apply(this, arguments);
	};
	HTMLCanvasElement.prototype.toDataURL = function() {
		const noise = getCanvasNoise(this);
		try {
			const ctx = this.getContext('2d');
			if (ctx && this.width > 0 && this.height > 0) {
				const imageData = origGetImageData.call(ctx, 0, 0, this.width, this.height);
				const n = Math.floor(noise * 255);
				for (let i = 0; i < imageData.data.length; i += 4) {
					imageData.data[i] = (imageData.data[i] + n) & 0xff;
				}
				ctx.putImageData(imageData, 0, 0);
			}
		} catch(e) {}
		return origToDataURL.apply(this, arguments);
	};

	// ═══════════════════════════════════════
	// 6. AUDIO FINGERPRINT
	// ═══════════════════════════════════════
	if (typeof AudioContext !== 'undefined') {
		const origCreateOscillator = AudioContext.prototype.createOscillator;
		AudioContext.prototype.createOscillator = function() {
			const osc = origCreateOscillator.apply(this, arguments);
			const origConnect = osc.connect.bind(osc);
			osc.connect = function(dest) {
				if (dest instanceof AnalyserNode) {
					const gain = this.context.createGain();
					gain.gain.value = 0.99999 + Math.random() * 0.00001;
					origConnect(gain);
					gain.connect(dest);
					return gain;
				}
				return origConnect(dest);
			};
			return osc;
		};
	}

	// ═══════════════════════════════════════
	// 7. FUNCTION toString PROTECTION
	// ═══════════════════════════════════════
	// Mọi function override phải trả native code khi toString
	// Dùng Map thay vì Proxy — khó detect hơn
	const nativeToString = Function.prototype.toString;
	const nativeFuncs = new Set();
	const overriddenFuncs = new Map();

	// Helper: đăng ký func override để trả về native code string
	const markAsNative = (fn, name) => {
		nativeFuncs.add(fn);
		overriddenFuncs.set(fn, name || 'toString');
	};

	Function.prototype.toString = function() {
		if (nativeFuncs.has(this)) {
			return 'function ' + (overriddenFuncs.get(this) || this.name || '') + '() { [native code] }';
		}
		return nativeToString.call(this);
	};
	markAsNative(Function.prototype.toString, 'toString');
	markAsNative(HTMLCanvasElement.prototype.toBlob, 'toBlob');
	markAsNative(HTMLCanvasElement.prototype.toDataURL, 'toDataURL');

	// ═══════════════════════════════════════
	// 8. IFRAME CONTENTWINDOW
	// ═══════════════════════════════════════
	try {
		Object.defineProperty(HTMLIFrameElement.prototype, 'contentWindow', {
			get: new Proxy(Object.getOwnPropertyDescriptor(HTMLIFrameElement.prototype, 'contentWindow').get, {
				apply: (target, thisArg, args) => {
					const iframe = Reflect.apply(target, thisArg, args);
					if (iframe) {
						Object.defineProperty(iframe, 'chrome', { get: () => window.chrome });
					}
					return iframe;
				}
			})
		});
	} catch(e) {}

	// ═══════════════════════════════════════
	// 9. SCREEN & WINDOW
	// ═══════════════════════════════════════
	Object.defineProperty(screen, 'colorDepth', { get: () => 24 });
	Object.defineProperty(screen, 'pixelDepth', { get: () => 24 });

	// ═══════════════════════════════════════
	// 10. HEADLESS DETECTION
	// ═══════════════════════════════════════
	// Notification
	if (!window.Notification) {
		window.Notification = { permission: 'default', requestPermission: () => Promise.resolve('default') };
	}

	// Battery API — return realistic data
	if (navigator.getBattery) {
		navigator.getBattery = () => Promise.resolve({
			charging: true, chargingTime: 0, dischargingTime: Infinity, level: 1,
			addEventListener: () => {}, removeEventListener: () => {},
		});
	}

	// Clipboard — phải tồn tại
	if (!navigator.clipboard) {
		navigator.clipboard = { writeText: () => Promise.resolve(), readText: () => Promise.resolve('') };
	}

	// MediaDevices
	if (navigator.mediaDevices && navigator.mediaDevices.enumerateDevices) {
		const origEnum = navigator.mediaDevices.enumerateDevices.bind(navigator.mediaDevices);
		navigator.mediaDevices.enumerateDevices = async () => {
			const devices = await origEnum();
			if (devices.length === 0) {
				return [
					{ deviceId: 'default', kind: 'audioinput', label: '', groupId: 'default' },
					{ deviceId: 'default', kind: 'videoinput', label: '', groupId: 'default' },
					{ deviceId: 'default', kind: 'audiooutput', label: '', groupId: 'default' },
				];
			}
			return devices;
		};
	}

	// ═══════════════════════════════════════
	// 11. WEBRTC LEAK PREVENTION
	// ═══════════════════════════════════════
	// Không block WebRTC hoàn toàn (sẽ bị detect), chỉ đảm bảo nó hoạt động bình thường

	// ═══════════════════════════════════════
	// 12. DATE/TIMEZONE
	// ═══════════════════════════════════════
	// Giữ timezone thật — không fake (fake timezone dễ bị detect)

	// ═══════════════════════════════════════
	// 13. PERIODIC CDC_ CLEANUP
	// ═══════════════════════════════════════
	// go-rod có thể inject cdc_ variables SAU page load → cleanup định kỳ
	const cdcCleanup = () => {
		try {
			for (const key of Object.keys(document)) {
				if (key.startsWith('cdc_') || key.startsWith('$cdc_')) delete document[key];
			}
			for (const key of Object.keys(window)) {
				if (key.startsWith('cdc_') || key.startsWith('$cdc_')) delete window[key];
			}
		} catch(e) {}
	};
	// Chạy mỗi 500ms trong 10 giây đầu
	let cdcCount = 0;
	const cdcInterval = setInterval(() => {
		cdcCleanup();
		if (++cdcCount >= 20) clearInterval(cdcInterval);
	}, 500);

	return true;
}`
