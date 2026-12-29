import { DOCUMENT } from '@angular/common';
import { Component, computed, DestroyRef, effect, inject, input, signal } from '@angular/core';
import { ListenVolumeService } from '../../core/services/listen-volume.service';

@Component({
  selector: 'app-listen-live',
  template: `
    <div class="listen-live">
      <div class="listen-live-controls">
        <button type="button" [class.active]="active()" [attr.aria-pressed]="active()"
          [attr.aria-label]="active() ? 'Detener escucha' : 'Escuchar en vivo'"
          [attr.title]="active() ? 'Detener escucha' : 'Escuchar en vivo'"
          (click)="active() ? stop() : start()">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8"
            stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            @if (active()) {
              <rect x="7" y="7" width="10" height="10" rx="1" fill="currentColor" stroke="none" />
            } @else {
              <path d="M4 13v-1a8 8 0 0 1 16 0v1" />
              <path d="M4 13h2a2 2 0 0 1 2 2v3a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-3a2 2 0 0 1 1-2ZM20 13h-2a2 2 0 0 0-2 2v3a2 2 0 0 0 2 2h1a2 2 0 0 0 2-2v-3a2 2 0 0 0-1-2Z" />
            }
          </svg>
        </button>
        <label>
          <span class="level-label">Nivel</span>
          <meter aria-label="Nivel de audio" min="-60" max="0" low="-33" high="-14" optimum="-23"
            [value]="level()" [attr.data-level]="levelZone()"
            [attr.aria-valuetext]="level() + ' dBFS, ' + levelLabel()"></meter>
          <span>{{ level() }} dBFS</span>
        </label>
      </div>
      <div class="level-legend" aria-label="Niveles de audio">
        <span><i class="low"></i>Bajo &lt; −33</span>
        <span><i class="good"></i>Bueno −33 a −14</span>
        <span><i class="high"></i>Alto &gt; −14 dBFS</span>
      </div>
      <label class="volume-control">
        <span>Volumen</span>
        <input #volumeInput type="range" min="0" max="300" step="10"
          [value]="listenVolume.volume()" [attr.aria-valuetext]="listenVolume.volume() + ' %'"
          (input)="setListenVolume(volumeInput)" />
        <span>{{ listenVolume.volume() }} %</span>
      </label>
      <span class="volume-note">Guardado en este navegador. Más de 100 % puede causar distorsión.</span>
      @if (message()) { <span class="listen-live-status" role="status">{{ message() }}</span> }
      @if (active() && unsupportedMode()) {
        <span class="listen-live-status" role="status">Modo de voz YSF no compatible; solo se escucha DN (VD2).</span>
      }
      @if (!active() && sharedActive()) {
        <span class="listen-live-status" role="status">Ya hay una conexión de escucha activa o finalizando. Pulsa para escuchar.</span>
      }
      @if (statusError()) { <span class="listen-live-status" role="status">{{ statusError() }}</span> }
      @if (listenVolume.error()) { <span class="listen-live-status" role="status">{{ listenVolume.error() }}</span> }
    </div>
  `,
  styles: [`
    .listen-live { margin: .75rem 1rem; }
    .listen-live-controls {
      display: flex; align-items: center; gap: .7rem; box-sizing: border-box; width: fit-content; max-width: 100%;
      padding: .45rem .7rem .45rem .45rem; border: 1px solid #334155;
      border-radius: .75rem; background: #0f172a;
    }
    button {
      display: grid; place-items: center; flex: none; width: 2.5rem; height: 2.5rem;
      padding: 0; border: 1px solid #6d5aa8; border-radius: .55rem;
      background: #29213f; color: #ddd6fe; cursor: pointer;
    }
    button:hover { background: #3b2d5a; }
    button.active { background: #6d28d9; border-color: #a78bfa; color: #fff; }
    button:focus-visible { outline: 2px solid #c4b5fd; outline-offset: 2px; }
    button svg { width: 1.3rem; height: 1.3rem; }
    label { display: flex; min-width: 0; align-items: center; gap: .5rem; color: #cbd5e1; font-size: .8rem; }
    .listen-live-controls label { white-space: nowrap; }
    .listen-live-controls label > span:last-child { min-width: 5rem; color: #e2e8f0; font-variant-numeric: tabular-nums; }
    .volume-control { margin-top: .5rem; max-width: 100%; }
    .volume-control input { width: 9rem; min-width: 0; max-width: 100%; accent-color: #a78bfa; }
    .volume-control span:last-child { flex: none; color: #e2e8f0; font-variant-numeric: tabular-nums; }
    .volume-note { display: block; margin-top: .25rem; color: #cbd5e1; font-size: .7rem; }
    meter { flex: 0 1 6rem; width: 6rem; min-width: 1.75rem; accent-color: var(--level-color); }
    meter[data-level="low"] { --level-color: #eab308; }
    meter[data-level="good"] { --level-color: #22c55e; }
    meter[data-level="high"] { --level-color: #ef4444; }
    meter::-webkit-meter-bar { background: #334155; border: 0; border-radius: .25rem; }
    meter::-webkit-meter-optimum-value { background: var(--level-color); }
    meter::-webkit-meter-suboptimum-value { background: var(--level-color); }
    meter::-webkit-meter-even-less-good-value { background: var(--level-color); }
    meter::-moz-meter-bar { background: var(--level-color); }
    .level-legend { display: flex; flex-wrap: wrap; gap: .3rem .6rem; margin-top: .35rem; color: #cbd5e1; font-size: .7rem; }
    .level-legend span { white-space: nowrap; }
    .level-legend i { display: inline-block; width: .55rem; height: .55rem; margin-right: .25rem; border-radius: .1rem; }
    .level-legend .low { background: #eab308; }
    .level-legend .good { background: #22c55e; }
    .level-legend .high { background: #ef4444; }
    .listen-live-status { display: block; margin-top: .4rem; color: #cbd5e1; font-size: .8rem; }
    @media (max-width: 360px) { .level-label { display: none; } }
  `],
})
export class ListenLiveComponent {
  private static playing?: ListenLiveComponent;
  readonly profileId = input('');
  readonly mode = input<'echolink' | 'nxdn' | 'ysf' | 'pysf' | 'dvswitch'>('echolink');
  /** Instancia del reflector propio; usar junto con mode="ysf". */
  readonly reflectorId = input('');
  private readonly endpoint = computed(() => {
    if (this.reflectorId()) return `reflectors/${encodeURIComponent(this.reflectorId())}/listen-live`;
    return this.mode() === 'echolink' ? 'listen-live' : `${this.mode()}-listen-live`;
  });
  readonly active = signal(false);
  readonly level = signal(-60);
  readonly levelZone = computed(() => this.level() < -33 ? 'low' : this.level() <= -14 ? 'good' : 'high');
  readonly levelLabel = computed(() => ({ low: 'bajo', good: 'bueno', high: 'alto' })[this.levelZone()]);
  readonly message = signal('');
  readonly sharedActive = signal(false);
  readonly statusError = signal('');
  readonly unsupportedMode = signal(false);
  readonly listenVolume = inject(ListenVolumeService);
  private readonly document = inject(DOCUMENT);
  private readonly destroyRef = inject(DestroyRef);
  private abort?: AbortController;
  private context?: AudioContext;
  private readonly gainNode = signal<GainNode | undefined>(undefined);
  private timer?: ReturnType<typeof setTimeout>;
  private nextTime = 0;
  private generation = 0;

  constructor() {
    effect(() => {
      const gain = this.gainNode();
      const volume = this.listenVolume.volume();
      if (gain) gain.gain.value = volume / 100;
    });
    effect((onCleanup) => {
      const profile = this.profileId();
      const endpoint = this.endpoint();
      this.stop();
      this.sharedActive.set(false);
      this.unsupportedMode.set(false);
      this.statusError.set('');
      const abort = new AbortController();
      let timer: ReturnType<typeof setTimeout> | undefined;
      const base = (this.document.querySelector('base')?.getAttribute('href') ?? '/').replace(/\/$/, '');
      const path = profile ? `/api/profiles/${encodeURIComponent(profile)}/${endpoint}/status` : `/api/${endpoint}/status`;
      const checkStatus = async () => {
        try {
          const response = await fetch(base + path, { signal: abort.signal, cache: 'no-store' });
          if (!response.ok) throw new Error(`código ${response.status}`);
          const status: unknown = await response.json();
          if (typeof status !== 'object' || status === null || !('active' in status) || typeof status.active !== 'boolean') {
            throw new Error('respuesta inválida');
          }
          if ('unsupportedMode' in status && typeof status.unsupportedMode !== 'boolean') {
            throw new Error('respuesta inválida');
          }
          if (abort.signal.aborted) return;
          this.sharedActive.set(status.active);
          this.unsupportedMode.set('unsupportedMode' in status && status.unsupportedMode === true);
          this.statusError.set('');
        } catch (error) {
          if (abort.signal.aborted) return;
          this.sharedActive.set(false);
          this.unsupportedMode.set(false);
          this.statusError.set(`No se pudo consultar el estado de escucha (${error instanceof Error ? error.message : 'error desconocido'}).`);
        }
        if (!abort.signal.aborted) timer = setTimeout(checkStatus, 5000);
      };
      void checkStatus();
      onCleanup(() => {
        abort.abort();
        if (timer) clearTimeout(timer);
      });
    });
    this.destroyRef.onDestroy(() => this.stop());
  }

  setListenVolume(input: HTMLInputElement): void {
    this.listenVolume.setVolume(input.valueAsNumber);
    input.value = String(this.listenVolume.volume());
  }

  async start(): Promise<void> {
    ListenLiveComponent.playing?.stop();
    this.stop();
    ListenLiveComponent.playing = this;
    const generation = this.generation;
    this.active.set(true);
    this.message.set('Conectando…');
    const abort = new AbortController();
    this.abort = abort;
    try {
      const context = new AudioContext();
      this.context = context;
      await context.resume();
      const base = (this.document.querySelector('base')?.getAttribute('href') ?? '/').replace(/\/$/, '');
      const profile = this.profileId();
      const endpoint = this.endpoint();
      const path = profile ? `/api/profiles/${encodeURIComponent(profile)}/${endpoint}` : `/api/${endpoint}`;
      const response = await fetch(base + path, { signal: abort.signal, cache: 'no-store' });
      if (!response.ok || !response.body) {
        throw new Error(response.status === 503
          ? this.mode() === 'echolink'
            ? 'Listen Live no está disponible. Revisa TLB, el cortafuegos y el registro de Ameriboard.'
            : `Listen Live ${this.mode().toUpperCase()} no está disponible. Revisa el reflector y el registro de Ameriboard.`
          : `El servicio respondió con código ${response.status}`);
      }
      if (generation !== this.generation) return;
      const gain = context.createGain();
      gain.gain.value = this.listenVolume.volume() / 100;
      gain.connect(context.destination);
      this.gainNode.set(gain);
      this.message.set('Escuchando');
      const reader = response.body.getReader();
      let leftover: number | undefined;
      while (true) {
        const { value, done } = await reader.read();
        if (done) {
          throw new Error('La transmisión finalizó');
        }
        if (generation !== this.generation) return;
        let bytes = value;
        if (leftover !== undefined) {
          bytes = new Uint8Array(value.length + 1);
          bytes[0] = leftover;
          bytes.set(value, 1);
        }
        const length = bytes.length - bytes.length % 2;
        leftover = bytes.length === length ? undefined : bytes[length];
        if (!length) continue;
        const samples = new Float32Array(length / 2);
        const view = new DataView(bytes.buffer, bytes.byteOffset, length);
        let sum = 0;
        for (let i = 0; i < samples.length; i++) {
          const sample = view.getInt16(i * 2, true) / 32768;
          samples[i] = sample;
          sum += sample * sample;
        }
        const db = Math.max(-60, Math.min(0, Math.round(20 * Math.log10(Math.sqrt(sum / samples.length) || 0.001))));
        this.level.set(db);
        if (this.timer) clearTimeout(this.timer);
        this.timer = setTimeout(() => this.level.set(-60), 500);
        const buffer = context.createBuffer(1, samples.length, 8000);
        buffer.copyToChannel(samples, 0);
        const source = context.createBufferSource();
        source.buffer = buffer;
        source.connect(gain);
        if (this.mode() !== 'echolink') {
          if (this.nextTime <= context.currentTime || this.nextTime > context.currentTime + 2) {
            this.nextTime = context.currentTime + 0.25;
          }
        } else {
          this.nextTime = Math.max(this.nextTime, context.currentTime + 0.05);
          if (this.nextTime > context.currentTime + 2) this.nextTime = context.currentTime + 0.05;
        }
        source.start(this.nextTime);
        this.nextTime += buffer.duration;
      }
    } catch (error) {
      if (generation === this.generation) {
        this.stop();
        this.message.set(error instanceof Error ? error.message : 'No se pudo reproducir el audio');
      }
    }
  }

  stop(): void {
    if (ListenLiveComponent.playing === this) ListenLiveComponent.playing = undefined;
    this.generation++;
    this.abort?.abort();
    this.abort = undefined;
    this.gainNode.set(undefined);
    if (this.context) void this.context.close();
    this.context = undefined;
    if (this.timer) clearTimeout(this.timer);
    this.timer = undefined;
    this.nextTime = 0;
    this.active.set(false);
    this.level.set(-60);
    this.message.set('');
  }
}
