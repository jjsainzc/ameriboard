import { DOCUMENT } from '@angular/common';
import { DestroyRef, Injectable, inject, signal } from '@angular/core';

@Injectable({ providedIn: 'root' })
export class ListenVolumeService {
  private readonly document = inject(DOCUMENT);
  private readonly destroyRef = inject(DestroyRef);
  private readonly base = (this.document.querySelector('base')?.getAttribute('href') ?? '/').replace(/\/$/, '');
  private readonly key = `ameriboard:${this.base}:listen-volume`;
  private storage?: Storage;
  private readonly currentVolume = signal(100);
  readonly volume = this.currentVolume.asReadonly();
  readonly error = signal('');

  constructor() {
    try {
      const storage = this.document.defaultView?.localStorage;
      if (!storage) throw new Error('Almacenamiento no disponible');
      this.storage = storage;
      this.readVolume(storage.getItem(this.key));
    } catch {
      this.error.set('No se pudo leer el volumen guardado en este navegador.');
    }
    const window = this.document.defaultView;
    if (window) {
      const onStorage = (event: StorageEvent) => {
        if (this.storage && event.storageArea === this.storage && (event.key === this.key || event.key === null)) {
          this.readVolume(event.key === null ? null : event.newValue);
        }
      };
      window.addEventListener('storage', onStorage);
      this.destroyRef.onDestroy(() => window.removeEventListener('storage', onStorage));
    }
  }

  setVolume(volume: number): void {
    if (!Number.isInteger(volume) || volume < 0 || volume > 300) {
      this.error.set('El volumen debe estar entre 0 % y 300 %.');
      return;
    }
    try {
      const storage = this.document.defaultView?.localStorage;
      if (!storage) throw new Error('Almacenamiento no disponible');
      storage.setItem(this.key, String(volume));
      this.storage = storage;
      this.currentVolume.set(volume);
      this.error.set('');
    } catch {
      this.error.set('No se pudo guardar el volumen en este navegador.');
    }
  }

  private readVolume(value: string | null): void {
    if (value === null) {
      this.currentVolume.set(100);
      this.error.set('');
      return;
    }
    const volume = Number(value);
    if (!value.trim() || !Number.isInteger(volume) || volume < 0 || volume > 300) {
      this.error.set('El volumen guardado no es válido. Ajusta el control de volumen.');
      return;
    }
    this.currentVolume.set(volume);
    this.error.set('');
  }
}
