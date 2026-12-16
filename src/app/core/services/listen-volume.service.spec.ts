import { DOCUMENT } from '@angular/common';
import { TestBed } from '@angular/core/testing';
import { ListenVolumeService } from './listen-volume.service';

describe('ListenVolumeService', () => {
  const key = 'ameriboard:/ameriboard:listen-volume';
  let storage: Storage;

  beforeEach(() => {
    storage = window.localStorage;
    storage.removeItem(key);
    TestBed.configureTestingModule({
      providers: [{
        provide: DOCUMENT,
        useValue: { querySelector: () => ({ getAttribute: () => '/ameriboard/' }), defaultView: window }
      }]
    });
  });

  afterEach(() => storage.removeItem(key));

  it('persists the selected volume for another service instance', () => {
    const service = TestBed.inject(ListenVolumeService);
    expect(service.volume()).toBe(100);
    service.setVolume(250);
    expect(storage.getItem(key)).toBe('250');
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({
      providers: [{
        provide: DOCUMENT,
        useValue: { querySelector: () => ({ getAttribute: () => '/ameriboard/' }), defaultView: window }
      }]
    });
    expect(TestBed.inject(ListenVolumeService).volume()).toBe(250);
  });

  it('rejects invalid values and handles changes from another tab', () => {
    const service = TestBed.inject(ListenVolumeService);
    service.setVolume(301);
    expect(service.volume()).toBe(100);
    expect(service.error()).toContain('entre 0 % y 300 %');
    window.dispatchEvent(new StorageEvent('storage', { key, newValue: '180', storageArea: storage }));
    expect(service.volume()).toBe(180);
    window.dispatchEvent(new StorageEvent('storage', { key, newValue: 'invalid', storageArea: storage }));
    expect(service.volume()).toBe(180);
    expect(service.error()).toContain('no es válido');
    window.dispatchEvent(new StorageEvent('storage', { key: null, storageArea: storage }));
    expect(service.volume()).toBe(100);
  });

  it('reports storage write errors without changing the active volume', () => {
    const service = TestBed.inject(ListenVolumeService);
    const setItem = vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => { throw new Error('denied'); });
    try {
      service.setVolume(200);
      expect(service.volume()).toBe(100);
      expect(service.error()).toContain('No se pudo guardar');
    } finally {
      setItem.mockRestore();
    }
  });
});
