import { TestBed } from '@angular/core/testing';
import { vi } from 'vitest';
import { ListenLiveComponent } from './listen-live.component';

describe('ListenLiveComponent', () => {
  afterEach(() => vi.unstubAllGlobals());

  it('stops the active stream when the selected site changes', async () => {
    const close = vi.fn().mockResolvedValue(undefined);
    vi.stubGlobal('AudioContext', class {
      resume() { return Promise.resolve(); }
      close = close;
    });
    let requestSignal: AbortSignal | undefined;
    vi.stubGlobal('fetch', vi.fn((_url: string, options: { signal: AbortSignal }) => {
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

  it('plays received PCM and reports its audio level', async () => {
    let samples: Float32Array | undefined;
    const start = vi.fn();
    vi.stubGlobal('AudioContext', class {
      currentTime = 0;
      destination = {};
      resume() { return Promise.resolve(); }
      close() { return Promise.resolve(); }
      createBuffer() {
        return { duration: 0.00025, copyToChannel: (value: Float32Array) => { samples = value; } };
      }
      createBufferSource() { return { buffer: null, connect: vi.fn(), start }; }
    });
    vi.stubGlobal('fetch', vi.fn(async () => new Response(new ReadableStream({
      start(controller) { controller.enqueue(new Uint8Array([0, 64, 0, 192])); },
    }))));
    const fixture = TestBed.createComponent(ListenLiveComponent);
    fixture.detectChanges();
    fixture.nativeElement.querySelector('button').click();
    await new Promise(resolve => setTimeout(resolve, 20));
    expect(Array.from(samples ?? [])).toEqual([0.5, -0.5]);
    expect(fixture.componentInstance.level()).toBe(-6);
    expect(start).toHaveBeenCalledOnce();
    fixture.destroy();
  });

  it('explains when Listen Live is unavailable', async () => {
    vi.stubGlobal('AudioContext', class {
      resume() { return Promise.resolve(); }
      close() { return Promise.resolve(); }
    });
    vi.stubGlobal('fetch', vi.fn(async () => new Response(null, { status: 503 })));
    const fixture = TestBed.createComponent(ListenLiveComponent);
    fixture.detectChanges();
    await fixture.componentInstance.start();
    expect(fixture.componentInstance.active()).toBe(false);
    expect(fixture.componentInstance.message()).toContain('cortafuegos');
    expect(fixture.componentInstance.message()).not.toContain('ffmpeg');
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
