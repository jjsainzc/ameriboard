import { TestBed } from '@angular/core/testing';
import { vi } from 'vitest';
import { ListenLiveComponent } from './listen-live.component';
import { ListenVolumeService } from '../../core/services/listen-volume.service';

describe('ListenLiveComponent', () => {
  beforeEach(() => vi.stubGlobal('fetch', vi.fn(async () => Response.json({ active: false }))));
  afterEach(() => vi.unstubAllGlobals());

  it('stops the active stream when the selected site changes', async () => {
    const close = vi.fn().mockResolvedValue(undefined);
    vi.stubGlobal('AudioContext', class {
      resume() { return Promise.resolve(); }
      close = close;
    });

    let requestSignal: AbortSignal | undefined;
    vi.stubGlobal('fetch', vi.fn((url: string, options: { signal: AbortSignal }) => {
      if (url.endsWith('/status')) return Promise.resolve(Response.json({ active: false }));
      requestSignal = options.signal;
      return new Promise<Response>(() => {});
    }));
    const fixture = TestBed.createComponent(ListenLiveComponent);
    fixture.detectChanges();
    fixture.nativeElement.querySelector('button').click();
    await Promise.resolve();
    fixture.detectChanges();
    expect(fixture.componentInstance.active()).toBe(true);
    expect(fixture.nativeElement.querySelector('button').getAttribute('aria-label')).toBe('Detener escucha');
    expect(fixture.nativeElement.querySelector('button svg rect')).not.toBeNull();
    expect(requestSignal?.aborted).toBe(false);

    fixture.componentRef.setInput('profileId', 'remote');
    fixture.detectChanges();
    expect(requestSignal?.aborted).toBe(true);
    expect(fixture.componentInstance.active()).toBe(false);
    expect(fixture.nativeElement.querySelector('button svg rect')).toBeNull();
    expect(close).toHaveBeenCalledOnce();
    fixture.destroy();
  });

  it('switches exclusively to NXDN using the remote profile URL', async () => {
    vi.stubGlobal('AudioContext', class {
      resume() { return Promise.resolve(); }
      close() { return Promise.resolve(); }
    });
    const calls: { url: string; signal: AbortSignal }[] = [];
    vi.stubGlobal('fetch', vi.fn((url: string, options: { signal: AbortSignal }) => {
      calls.push({ url, signal: options.signal });
      if (url.endsWith('/status')) return Promise.resolve(Response.json({ active: false }));
      return new Promise<Response>(() => {});
    }));
    const echo = TestBed.createComponent(ListenLiveComponent);
    const nxdn = TestBed.createComponent(ListenLiveComponent);
    nxdn.componentRef.setInput('mode', 'nxdn');
    nxdn.componentRef.setInput('profileId', 'remote');
    echo.detectChanges();
    nxdn.detectChanges();
    void echo.componentInstance.start();
    await Promise.resolve();
    const echoRequest = calls.find(call => call.url.endsWith('/api/listen-live'));
    expect(echoRequest?.signal.aborted).toBe(false);
    void nxdn.componentInstance.start();
    await Promise.resolve();
    expect(echoRequest?.signal.aborted).toBe(true);
    expect(echo.componentInstance.active()).toBe(false);
    expect(nxdn.componentInstance.active()).toBe(true);
    expect(calls.some(call => call.url.endsWith('/api/profiles/remote/nxdn-listen-live'))).toBe(true);
    expect(calls.some(call => call.url.endsWith('/api/profiles/remote/nxdn-listen-live/status'))).toBe(true);
    echo.destroy();
    nxdn.destroy();
  });

  it('plays received PCM and reports its audio level', async () => {
    let samples: Float32Array | undefined;
    const start = vi.fn();
    const gain = { gain: { value: 1 }, connect: vi.fn() };
    const connect = vi.fn();
    vi.stubGlobal('AudioContext', class {
      currentTime = 0;
      destination = {};
      resume() { return Promise.resolve(); }
      close() { return Promise.resolve(); }
      createBuffer() {
        return { duration: 0.00025, copyToChannel: (value: Float32Array) => { samples = value; } };
      }
      createGain() { return gain; }
      createBufferSource() { return { buffer: null, connect, start }; }
    });
    vi.stubGlobal('fetch', vi.fn(async (url: string) => url.endsWith('/status') ? Response.json({ active: false }) : new Response(new ReadableStream({
      start(controller) { controller.enqueue(new Uint8Array([0, 64, 0, 192])); },
    }))));
    const fixture = TestBed.createComponent(ListenLiveComponent);
    const volume = TestBed.inject(ListenVolumeService);
    volume.setVolume(200);
    fixture.detectChanges();
    fixture.nativeElement.querySelector('button').click();
    await new Promise(resolve => setTimeout(resolve, 20));
    expect(Array.from(samples ?? [])).toEqual([0.5, -0.5]);
    expect(fixture.componentInstance.level()).toBe(-6);
    expect(connect).toHaveBeenCalledWith(gain);
    expect(gain.gain.value).toBe(2);
    const slider = fixture.nativeElement.querySelector('input[type="range"]') as HTMLInputElement;
    slider.value = '300';
    slider.dispatchEvent(new Event('input'));
    fixture.detectChanges();
    expect(gain.gain.value).toBe(3);
    expect(fixture.componentInstance.level()).toBe(-6);
    expect(start).toHaveBeenCalledOnce();
    fixture.destroy();
    volume.setVolume(100);
  });

  it('lets visitors adjust the shared browser volume and reports storage errors', () => {
    const volume = TestBed.inject(ListenVolumeService);
    volume.setVolume(100);
    const first = TestBed.createComponent(ListenLiveComponent);
    const second = TestBed.createComponent(ListenLiveComponent);
    second.componentRef.setInput('mode', 'nxdn');
    first.detectChanges();
    second.detectChanges();
    const slider = first.nativeElement.querySelector('input[type="range"]') as HTMLInputElement;
    expect(slider.closest('label')?.textContent).toContain('Volumen');
    slider.value = '200';
    slider.dispatchEvent(new Event('input'));
    first.detectChanges();
    second.detectChanges();
    expect(slider.getAttribute('aria-valuetext')).toBe('200 %');
    expect((second.nativeElement.querySelector('input[type="range"]') as HTMLInputElement).value).toBe('200');
    const setItem = vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => { throw new Error('denied'); });
    try {
      slider.value = '250';
      slider.dispatchEvent(new Event('input'));
      first.detectChanges();
      expect(slider.value).toBe('200');
      expect(first.nativeElement.textContent).toContain('No se pudo guardar el volumen');
    } finally {
      setItem.mockRestore();
      volume.setVolume(100);
      first.destroy();
      second.destroy();
    }
  });

  it('plays NXDN chunks contiguously despite variable arrival times', async () => {
    let now = 0;
    let stream!: ReadableStreamDefaultController<Uint8Array>;
    const starts: number[] = [];
    vi.stubGlobal('AudioContext', class {
      get currentTime() { return now; }
      destination = {};
      resume() { return Promise.resolve(); }
      close() { return Promise.resolve(); }
      createBuffer(_channels: number, length: number, rate: number) {
        return { duration: length / rate, copyToChannel: vi.fn() };
      }
      createGain() { return { gain: { value: 1 }, connect: vi.fn() }; }
      createBufferSource() { return { buffer: null, connect: vi.fn(), start: (time: number) => starts.push(time) }; }
    });
    vi.stubGlobal('fetch', vi.fn(async (url: string) => url.endsWith('/status')
      ? Response.json({ active: false })
      : new Response(new ReadableStream({ start(controller) { stream = controller; } }))));
    const fixture = TestBed.createComponent(ListenLiveComponent);
    fixture.componentRef.setInput('mode', 'nxdn');
    fixture.detectChanges();
    void fixture.componentInstance.start();
    await new Promise(resolve => setTimeout(resolve, 0));
    for (const arrival of [0, 0.12, 0.14, 0.27, 0.31]) {
      now = arrival;
      stream.enqueue(new Uint8Array(1280));
      await new Promise(resolve => setTimeout(resolve, 0));
    }
    expect(starts).toHaveLength(5);
    expect(starts[0]).toBeGreaterThan(0.12);
    expect(starts[0]).toBeLessThan(0.5);
    for (let i = 1; i < starts.length; i++) {
      expect(starts[i]).toBeCloseTo(starts[i - 1] + 0.08, 6);
    }
    now = 3;
    stream.enqueue(new Uint8Array(1280));
    await new Promise(resolve => setTimeout(resolve, 0));
    expect(starts[5]).toBeGreaterThan(now);
    expect(starts[5]).toBeLessThan(now + 0.5);
    fixture.destroy();
  });

  it('switches to YSF and warns about unsupported voice modes', async () => {
    vi.stubGlobal('AudioContext', class {
      resume() { return Promise.resolve(); }
      close() { return Promise.resolve(); }
    });
    const calls: { url: string; signal: AbortSignal }[] = [];
    vi.stubGlobal('fetch', vi.fn((url: string, options: { signal: AbortSignal }) => {
      calls.push({ url, signal: options.signal });
      if (url.endsWith('/status')) return Promise.resolve(Response.json({ active: true, unsupportedMode: true }));
      return new Promise<Response>(() => {});
    }));
    const nxdn = TestBed.createComponent(ListenLiveComponent);
    nxdn.componentRef.setInput('mode', 'nxdn');
    const ysf = TestBed.createComponent(ListenLiveComponent);
    ysf.componentRef.setInput('mode', 'ysf');
    ysf.componentRef.setInput('profileId', 'remote');
    nxdn.detectChanges();
    ysf.detectChanges();
    void nxdn.componentInstance.start();
    await Promise.resolve();
    const oldRequest = calls.find(call => call.url.endsWith('/api/nxdn-listen-live'));
    void ysf.componentInstance.start();
    await new Promise(resolve => setTimeout(resolve, 0));
    ysf.detectChanges();
    expect(oldRequest?.signal.aborted).toBe(true);
    expect(nxdn.componentInstance.active()).toBe(false);
    expect(calls.some(call => call.url.endsWith('/api/profiles/remote/ysf-listen-live'))).toBe(true);
    expect(calls.some(call => call.url.endsWith('/api/profiles/remote/ysf-listen-live/status'))).toBe(true);
    expect(ysf.nativeElement.textContent).toContain('solo se escucha DN (VD2)');
    nxdn.destroy();
    ysf.destroy();
  });

  it('switches from YSF to the independent pYSF stream', async () => {
    vi.stubGlobal('AudioContext', class {
      resume() { return Promise.resolve(); }
      close() { return Promise.resolve(); }
    });
    const calls: { url: string; signal: AbortSignal }[] = [];
    vi.stubGlobal('fetch', vi.fn((url: string, options: { signal: AbortSignal }) => {
      calls.push({ url, signal: options.signal });
      if (url.endsWith('/status')) return Promise.resolve(Response.json({ active: true, unsupportedMode: true }));
      return new Promise<Response>(() => {});
    }));
    const ysf = TestBed.createComponent(ListenLiveComponent);
    ysf.componentRef.setInput('mode', 'ysf');
    const pysf = TestBed.createComponent(ListenLiveComponent);
    pysf.componentRef.setInput('mode', 'pysf');
    pysf.componentRef.setInput('profileId', 'remote');
    ysf.detectChanges();
    pysf.detectChanges();
    void ysf.componentInstance.start();
    await Promise.resolve();
    const oldRequest = calls.find(call => call.url.endsWith('/api/ysf-listen-live'));
    void pysf.componentInstance.start();
    await new Promise(resolve => setTimeout(resolve, 0));
    pysf.detectChanges();
    expect(oldRequest?.signal.aborted).toBe(true);
    expect(ysf.componentInstance.active()).toBe(false);
    expect(calls.some(call => call.url.endsWith('/api/profiles/remote/pysf-listen-live'))).toBe(true);
    expect(calls.some(call => call.url.endsWith('/api/profiles/remote/pysf-listen-live/status'))).toBe(true);
    expect(pysf.nativeElement.textContent).toContain('solo se escucha DN (VD2)');
    ysf.destroy();
    pysf.destroy();
  });

  it('switches exclusively to DVSwitch through the remote profile', async () => {
    vi.stubGlobal('AudioContext', class {
      resume() { return Promise.resolve(); }
      close() { return Promise.resolve(); }
    });
    const calls: { url: string; signal: AbortSignal }[] = [];
    vi.stubGlobal('fetch', vi.fn((url: string, options: { signal: AbortSignal }) => {
      calls.push({ url, signal: options.signal });
      if (url.endsWith('/status')) return Promise.resolve(Response.json({ active: false }));
      return new Promise<Response>(() => {});
    }));
    const echo = TestBed.createComponent(ListenLiveComponent);
    const dv = TestBed.createComponent(ListenLiveComponent);
    dv.componentRef.setInput('mode', 'dvswitch');
    dv.componentRef.setInput('profileId', 'remote');
    echo.detectChanges();
    dv.detectChanges();
    void echo.componentInstance.start();
    await Promise.resolve();
    const oldRequest = calls.find(call => call.url.endsWith('/api/listen-live'));
    void dv.componentInstance.start();
    await Promise.resolve();
    expect(oldRequest?.signal.aborted).toBe(true);
    expect(echo.componentInstance.active()).toBe(false);
    expect(calls.some(call => call.url.endsWith('/api/profiles/remote/dvswitch-listen-live'))).toBe(true);
    expect(calls.some(call => call.url.endsWith('/api/profiles/remote/dvswitch-listen-live/status'))).toBe(true);
    echo.destroy();
    dv.destroy();
  });

  it('explains when Listen Live is unavailable', async () => {
    vi.stubGlobal('AudioContext', class {
      resume() { return Promise.resolve(); }
      close() { return Promise.resolve(); }
    });
    vi.stubGlobal('fetch', vi.fn(async (url: string) => url.endsWith('/status') ? Response.json({ active: false }) : new Response(null, { status: 503 })));
    const fixture = TestBed.createComponent(ListenLiveComponent);
    fixture.detectChanges();
    await fixture.componentInstance.start();
    expect(fixture.componentInstance.active()).toBe(false);
    expect(fixture.componentInstance.message()).toContain('cortafuegos');
    fixture.destroy();
  });

  it('reports an existing shared connection and checks the selected remote profile', async () => {
    const fetchStatus = vi.fn(async (url: string) => Response.json({ active: !url.includes('/profiles/') }));
    vi.stubGlobal('fetch', fetchStatus);
    const fixture = TestBed.createComponent(ListenLiveComponent);
    fixture.detectChanges();
    await new Promise(resolve => setTimeout(resolve, 0));
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('Ya hay una conexión de escucha activa');
    expect(fixture.componentInstance.active()).toBe(false);
    expect(fixture.nativeElement.querySelector('button').getAttribute('aria-label')).toBe('Escuchar en vivo');

    fixture.componentRef.setInput('profileId', 'remote id');
    fixture.detectChanges();
    await new Promise(resolve => setTimeout(resolve, 0));
    fixture.detectChanges();
    expect(fetchStatus.mock.calls.at(-1)?.[0]).toContain('/api/profiles/remote%20id/listen-live/status');
    expect(fixture.nativeElement.textContent).not.toContain('Ya hay una conexión de escucha activa');
    fixture.destroy();
  });

  it('reports status errors instead of claiming there is no connection', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => new Response(null, { status: 502 })));
    const fixture = TestBed.createComponent(ListenLiveComponent);
    fixture.detectChanges();
    await new Promise(resolve => setTimeout(resolve, 0));
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('No se pudo consultar el estado de escucha (código 502)');
    fixture.destroy();
  });

  it('updates the shared state and stops polling after destruction', async () => {
    vi.useFakeTimers();
    try {
      const fetchStatus = vi.fn()
        .mockResolvedValueOnce(Response.json({ active: true }))
        .mockResolvedValue(Response.json({ active: false }));
      vi.stubGlobal('fetch', fetchStatus);
      const fixture = TestBed.createComponent(ListenLiveComponent);
      fixture.detectChanges();
      await vi.advanceTimersByTimeAsync(0);
      expect(fixture.componentInstance.sharedActive()).toBe(true);
      await vi.advanceTimersByTimeAsync(5000);
      expect(fixture.componentInstance.sharedActive()).toBe(false);
      fixture.destroy();
      await vi.advanceTimersByTimeAsync(10000);
      expect(fetchStatus).toHaveBeenCalledTimes(2);
    } finally {
      vi.useRealTimers();
    }
  });

  it('ignores a late response from the previously selected site', async () => {
    let resolveLocal!: (response: Response) => void;
    vi.stubGlobal('fetch', vi.fn((url: string) => url.includes('/profiles/')
      ? Promise.resolve(Response.json({ active: false }))
      : new Promise<Response>(resolve => { resolveLocal = resolve; })));
    const fixture = TestBed.createComponent(ListenLiveComponent);
    fixture.detectChanges();
    fixture.componentRef.setInput('profileId', 'remote');
    fixture.detectChanges();
    await new Promise(resolve => setTimeout(resolve, 0));
    resolveLocal(Response.json({ active: true }));
    await new Promise(resolve => setTimeout(resolve, 0));
    expect(fixture.componentInstance.sharedActive()).toBe(false);
    fixture.destroy();
  });

  it('uses the specified level colors at the threshold boundaries', () => {
    const fixture = TestBed.createComponent(ListenLiveComponent);
    fixture.detectChanges();
    for (const [level, zone, label] of [
      [-34, 'low', 'bajo'],
      [-33, 'good', 'bueno'],
      [-14, 'good', 'bueno'],
      [-13, 'high', 'alto'],
    ] as const) {
      fixture.componentInstance.level.set(level);
      fixture.detectChanges();
      const meter = fixture.nativeElement.querySelector('meter') as HTMLMeterElement;
      expect(meter.getAttribute('data-level')).toBe(zone);
      expect(meter.getAttribute('aria-valuetext')).toBe(`${level} dBFS, ${label}`);
    }
    fixture.destroy();
  });
});
