import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { ReflectorAdminComponent, ReflectorInstance } from './reflector-admin.component';

describe('ReflectorAdminComponent remote management', () => {
  it('loads and updates reflectors through the selected remote profile', async () => {
    await TestBed.configureTestingModule({
      imports: [ReflectorAdminComponent],
      providers: [provideHttpClient(), provideHttpClientTesting()]
    }).compileComponents();
    const fixture = TestBed.createComponent(ReflectorAdminComponent);
    const http = TestBed.inject(HttpTestingController);
    fixture.componentRef.setInput('profileId', 'remote-site');
    fixture.detectChanges();

    const url = '/api/profiles/remote-site/reflectors';
    expect(fixture.nativeElement.textContent).toContain('Cargando reflectores...');
    expect(fixture.nativeElement.textContent).not.toContain('No hay reflectores propios configurados.');
    expect((fixture.nativeElement.querySelector('button[data-icon="➕"]') as HTMLButtonElement).disabled).toBe(true);
    const remoteReflector: ReflectorInstance = {
      id: '0123456789ab', name: 'GO-SALA', description: '', number: 12345, port: 42002,
      enabled: true, bridgeGroup: '', txTimeout: 180, checkCallsign: true, running: true
    };
    const load = http.expectOne(url);
    expect(load.request.headers.get('X-Ameriboard-Request')).toBe('1');
    load.flush([remoteReflector]);
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).not.toContain('Cargando reflectores...');
    expect(fixture.nativeElement.textContent).toContain('GO-SALA');
    expect((fixture.nativeElement.querySelector('button[data-icon="➕"]') as HTMLButtonElement).disabled).toBe(false);
    expect(fixture.nativeElement.textContent).toContain('Agregar reflector');
    http.expectNone('/api/admin/echolink-bridge');

    (fixture.nativeElement.querySelector('dialog') as HTMLDialogElement).close = () => {};
    fixture.componentInstance.form.patchValue({ name: 'GO-NUEVA' });
    fixture.componentInstance.editing.set(remoteReflector.id);
    fixture.componentInstance.save();
    const update = http.expectOne(`${url}/${remoteReflector.id}`);
    expect(update.request.method).toBe('PUT');
    expect(update.request.body).toEqual({ id: remoteReflector.id, ...fixture.componentInstance.form.getRawValue() });
    update.flush({});

    const reload = http.expectOne(url);
    reload.flush([{ ...remoteReflector, name: 'GO-NUEVA' }]);
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('GO-NUEVA');

    fixture.destroy();
    http.verify();
  });

  it('creates a reflector on the selected remote profile', async () => {
    await TestBed.configureTestingModule({
      imports: [ReflectorAdminComponent],
      providers: [provideHttpClient(), provideHttpClientTesting()]
    }).compileComponents();
    const fixture = TestBed.createComponent(ReflectorAdminComponent);
    const http = TestBed.inject(HttpTestingController);
    fixture.componentRef.setInput('profileId', 'remote-site');
    fixture.detectChanges();
    http.expectOne('/api/profiles/remote-site/reflectors').flush([]);

    (fixture.nativeElement.querySelector('dialog') as HTMLDialogElement).close = () => {};
    fixture.componentInstance.form.patchValue({ name: 'GO-SALA' });
    fixture.componentInstance.editing.set('');
    fixture.componentInstance.save();
    const create = http.expectOne('/api/profiles/remote-site/reflectors');
    expect(create.request.method).toBe('POST');
    expect(create.request.body.name).toBe('GO-SALA');
    create.flush({ id: '0123456789ab' });

    http.expectOne('/api/profiles/remote-site/reflectors').flush([]);
    fixture.destroy();
    http.verify();
  });

  it('does not present a load failure as an empty reflector list', async () => {
    await TestBed.configureTestingModule({
      imports: [ReflectorAdminComponent],
      providers: [provideHttpClient(), provideHttpClientTesting()]
    }).compileComponents();
    const fixture = TestBed.createComponent(ReflectorAdminComponent);
    const http = TestBed.inject(HttpTestingController);
    fixture.componentRef.setInput('profileId', 'remote-site');
    fixture.detectChanges();

    http.expectOne('/api/profiles/remote-site/reflectors')
      .flush({ message: 'Sitio remoto no disponible' }, { status: 503, statusText: 'Unavailable' });
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('[role="alert"]')?.textContent).toContain('Sitio remoto no disponible');
    expect(fixture.nativeElement.textContent).not.toContain('No hay reflectores propios configurados.');
    expect(fixture.nativeElement.textContent).not.toContain('Cargando reflectores...');

    fixture.destroy();
    http.verify();
  });
});
