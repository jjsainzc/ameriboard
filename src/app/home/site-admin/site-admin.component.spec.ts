import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { ActivatedRoute, convertToParamMap, provideRouter } from '@angular/router';
import { SiteAdminComponent } from './site-admin.component';
import { DEFAULT_MONITORING } from '../../core/services/reflector.service';

describe('SiteAdminComponent', () => {
  it('creates the first administrator and opens the administration page', async () => {
    await TestBed.configureTestingModule({
      imports: [SiteAdminComponent],
      providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()]
    }).compileComponents();
    const fixture = TestBed.createComponent(SiteAdminComponent);
    const component = fixture.componentInstance;
    const http = TestBed.inject(HttpTestingController);
    fixture.detectChanges();
    http.expectOne(request => request.url.endsWith('/api/admin/profiles'))
      .flush({}, { status: 401, statusText: 'Unauthorized' });
    http.expectOne(request => request.url.endsWith('/api/admin/setup')).flush({ required: true });
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('Crear administrador');
    component.setupForm.setValue({ password: '12345678', confirm: 'different password' });
    component.setup();
    http.expectNone(request => request.method === 'POST');
    const passwordInput = fixture.nativeElement.querySelector('#setup-password') as HTMLInputElement;
    expect(passwordInput.type).toBe('password');
    (fixture.nativeElement.querySelector('input[type="checkbox"]') as HTMLInputElement).click();
    fixture.detectChanges();
    expect(passwordInput.type).toBe('text');
    component.setupForm.patchValue({ confirm: '12345678' });
    component.setup();
    const create = http.expectOne(request => request.method === 'POST' && request.url.endsWith('/api/admin/setup'));
    expect(create.request.body).toEqual({ password: '12345678' });
    create.flush(null, { status: 204, statusText: 'No Content' });
    http.expectOne(request => request.method === 'GET' && request.url.endsWith('/api/admin/profiles')).flush([]);
    http.expectOne(request => request.method === 'GET' && request.url.endsWith('/api/admin/settings'))
      .flush({ title: 'Ameriboard', subtitle: 'Panel de monitoreo de YSF, EchoLink y DVSwitch', dvSwitchTitle: 'Actividad digital vía DVSwitch' });
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('Administrador creado');
    expect(component.setupForm.value.password).toBe('');
    expect(component.mainSettingsForm.value.title).toBe('Ameriboard');
    fixture.destroy();
    http.verify();
  });

  it('creates a hidden site and preserves its password when editing', async () => {
    await TestBed.configureTestingModule({
      imports: [SiteAdminComponent],
      providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()]
    }).compileComponents();
    const fixture = TestBed.createComponent(SiteAdminComponent);
    const component = fixture.componentInstance;
    const http = TestBed.inject(HttpTestingController);
    fixture.detectChanges();
    http.expectOne(request => request.url.endsWith('/api/admin/profiles')).flush([]);
    http.expectOne(request => request.url.endsWith('/api/admin/settings'))
      .flush({
        title: 'Título original', subtitle: 'Subtítulo original', dvSwitchTitle: 'Actividad digital vía DVSwitch'
      });
    fixture.detectChanges();
    component.mainSettingsForm.setValue({
      title: 'Título actualizado', subtitle: 'Nuevo subtítulo', dvSwitchTitle: 'Actividad local', nxdnTitle: 'NXDN local',
      echolinkTitle: 'EchoLink local',
      monitoring: { ...DEFAULT_MONITORING, nxdn: false }
    });
    component.saveMainSettings();
    const settingsUpdate = http.expectOne(request => request.method === 'PUT' && request.url.endsWith('/api/admin/settings'));
    expect(settingsUpdate.request.body).toEqual({
      title: 'Título actualizado', subtitle: 'Nuevo subtítulo', dvSwitchTitle: 'Actividad local', nxdnTitle: 'NXDN local',
      echolinkTitle: 'EchoLink local',
      monitoring: { ...DEFAULT_MONITORING, nxdn: false }
    });
    expect(settingsUpdate.request.headers.get('X-Ameriboard-Request')).toBe('1');
    settingsUpdate.flush({
      title: 'Título actualizado', subtitle: 'Nuevo subtítulo', dvSwitchTitle: 'Actividad local', nxdnTitle: 'NXDN local',
      echolinkTitle: 'EchoLink local',
      monitoring: { ...DEFAULT_MONITORING, nxdn: false }
    });
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('Configuración principal guardada');
    const dialog = fixture.nativeElement.querySelector('[aria-labelledby="site-dialog-title"]') as HTMLDialogElement;
    dialog.showModal = vi.fn(() => dialog.setAttribute('open', ''));
    dialog.close = vi.fn(() => dialog.removeAttribute('open'));
    expect(dialog.open).toBe(false);
    const addButton = Array.from(fixture.nativeElement.querySelectorAll('button') as NodeListOf<HTMLButtonElement>)
      .find(button => button.textContent?.trim() === 'Agregar sitio');
    expect(addButton).toBeDefined();
    addButton!.click();
    fixture.detectChanges();
    expect(dialog.open).toBe(true);
    expect(dialog.querySelector('#site-dialog-title')?.textContent).toContain('Agregar sitio');
    component.siteForm.setValue({
      name: 'Sitio', url: 'https://example.org/ameriboard', password: 'a secure password', visible: false,
      title: 'Mi reflector', subtitle: '', badge: 'Zona', dvSwitchTitle: 'Actividad remota', nxdnTitle: 'NXDN remoto',
      echolinkTitle: 'EchoLink remoto',
      monitoring: { ...DEFAULT_MONITORING }
    });
    const remoteForm = fixture.nativeElement.querySelector('#site-name').closest('form');
    (remoteForm.querySelector('input[formControlName="echolink"]') as HTMLInputElement).click();
    (remoteForm.querySelector('input[formControlName="dvSwitch"]') as HTMLInputElement).click();
    component.save();
    const create = http.expectOne(request => request.method === 'POST' && request.url.endsWith('/api/admin/profiles'));
    expect(create.request.body.visible).toBe(false);
    expect(create.request.body.password).toBe('a secure password');
    expect(create.request.body.monitoring).toEqual({ ysf: true, nxdn: true, echolink: false, dvSwitch: false });
    expect(create.request.body.header).toEqual({
      title: 'Mi reflector', subtitle: '', badge: 'Zona', dvSwitchTitle: 'Actividad remota', nxdnTitle: 'NXDN remoto',
      echolinkTitle: 'EchoLink remoto'
    });
    expect(create.request.headers.get('X-Ameriboard-Request')).toBe('1');
    create.flush({ id: '1', name: 'Sitio', url: 'https://example.org/ameriboard', visible: false });
    http.expectOne(request => request.method === 'GET' && request.url.endsWith('/api/admin/profiles'))
      .flush([{ id: '1', name: 'Sitio', url: 'https://example.org/ameriboard', visible: false,
        monitoring: { ysf: true, nxdn: true, echolink: false, dvSwitch: false },
        header: { title: 'Mi reflector', subtitle: '', badge: 'Zona', dvSwitchTitle: 'Actividad remota',
          nxdnTitle: 'NXDN remoto', echolinkTitle: 'EchoLink remoto' } }]);
    http.expectOne(request => request.method === 'GET' && request.url.endsWith('/api/admin/settings'))
      .flush({ title: 'Título actualizado', subtitle: 'Nuevo subtítulo', dvSwitchTitle: 'Actividad local' });
    fixture.detectChanges();
    expect(dialog.open).toBe(false);
    const editButton = Array.from(fixture.nativeElement.querySelectorAll('button') as NodeListOf<HTMLButtonElement>)
      .find(button => button.textContent?.trim() === 'Editar');
    expect(editButton).toBeDefined();
    editButton!.click();
    fixture.detectChanges();
    expect(dialog.open).toBe(true);
    expect(dialog.querySelector('#site-dialog-title')?.textContent).toContain('Editar sitio');
    expect(component.siteForm.value.password).toBe('');
    expect(component.siteForm.value.title).toBe('Mi reflector');
    expect(component.siteForm.value.dvSwitchTitle).toBe('Actividad remota');
    expect(component.siteForm.value.nxdnTitle).toBe('NXDN remoto');
    expect(component.siteForm.value.monitoring).toEqual({ ysf: true, nxdn: true, echolink: false, dvSwitch: false });
    dialog.dispatchEvent(new Event('cancel', { cancelable: true }));
    fixture.detectChanges();
    expect(dialog.open).toBe(false);
    editButton!.click();
    fixture.detectChanges();
    expect(dialog.open).toBe(true);
    component.save();
    const update = http.expectOne(request => request.method === 'PUT' && request.url.endsWith('/api/admin/profiles/1'));
    expect(update.request.body.password).toBe('');
    expect(update.request.body.header.badge).toBe('Zona');
    expect(update.request.body.header.dvSwitchTitle).toBe('Actividad remota');
    expect(update.request.body.header.nxdnTitle).toBe('NXDN remoto');
    expect(update.request.body.header.echolinkTitle).toBe('EchoLink remoto');
    expect(update.request.body.monitoring).toEqual({ ysf: true, nxdn: true, echolink: false, dvSwitch: false });
    dialog.dispatchEvent(new Event('cancel', { cancelable: true }));
    expect(dialog.open).toBe(true);
    update.flush('error', { status: 500, statusText: 'Error' });
    fixture.detectChanges();
    expect(dialog.open).toBe(true);
    expect(dialog.querySelector('[role="alert"]')?.textContent).toContain('No se pudo guardar el perfil');
    component.siteForm.controls.monitoring.controls.dvSwitch.setValue(true);
    component.save();
    http.expectOne(request => request.method === 'PUT' && request.url.endsWith('/api/admin/profiles/1')).flush({});
    fixture.detectChanges();
    expect(editButton!.disabled).toBe(true);
    http.expectOne(request => request.method === 'GET' && request.url.endsWith('/api/admin/profiles'))
      .flush([{ id: '1', name: 'Sitio', url: 'https://example.org/ameriboard', visible: false,
        monitoring: { ysf: true, nxdn: true, echolink: false, dvSwitch: true } }]);
    http.expectOne(request => request.method === 'GET' && request.url.endsWith('/api/admin/settings'))
      .flush({ title: 'Título actualizado', subtitle: 'Nuevo subtítulo', dvSwitchTitle: 'Actividad local' });
    fixture.detectChanges();
    expect(dialog.open).toBe(false);
    expect(editButton!.disabled).toBe(false);
    editButton!.click();
    expect(component.siteForm.controls.monitoring.controls.dvSwitch.value).toBe(true);
    fixture.destroy();
    http.verify();
  });

  it('closes the dialog and displays the error when the session expires', async () => {
    await TestBed.configureTestingModule({
      imports: [SiteAdminComponent],
      providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting()]
    }).compileComponents();
    const fixture = TestBed.createComponent(SiteAdminComponent);
    const http = TestBed.inject(HttpTestingController);
    fixture.detectChanges();
    http.expectOne(request => request.url.endsWith('/api/admin/profiles')).flush([]);
    http.expectOne(request => request.url.endsWith('/api/admin/settings'))
      .flush({ title: 'Local', subtitle: '', dvSwitchTitle: 'Actividad' });
    fixture.detectChanges();
    const dialog = fixture.nativeElement.querySelector('[aria-labelledby="site-dialog-title"]') as HTMLDialogElement;
    dialog.showModal = () => dialog.setAttribute('open', '');
    dialog.close = () => dialog.removeAttribute('open');
    fixture.componentInstance.add();
    fixture.componentInstance.siteForm.patchValue({ name: 'Remoto', url: 'https://example.org', password: '12345678' });
    fixture.componentInstance.save();
    http.expectOne(request => request.method === 'POST' && request.url.endsWith('/api/admin/profiles'))
      .flush({ message: 'Sesión caducada' }, { status: 401, statusText: 'Unauthorized' });
    fixture.detectChanges();
    expect(fixture.nativeElement.querySelector('dialog')).toBeNull();
    expect(fixture.nativeElement.querySelector('[role="alert"]')?.textContent).toContain('Sesión caducada');
    fixture.destroy();
    http.verify();
  });

  it('shows only the own reflectors on the admin/reflectors route', async () => {
    await TestBed.configureTestingModule({
      imports: [SiteAdminComponent],
      providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting(),
        { provide: ActivatedRoute, useValue: { snapshot: { data: { section: 'reflectors' } } } }]
    }).compileComponents();
    const fixture = TestBed.createComponent(SiteAdminComponent);
    const http = TestBed.inject(HttpTestingController);
    fixture.detectChanges();
    http.expectOne(request => request.url.endsWith('/api/admin/profiles')).flush([]);
    http.expectOne(request => request.url.endsWith('/api/admin/settings'))
      .flush({ title: 'Local', subtitle: '', dvSwitchTitle: 'Actividad' });
    fixture.detectChanges();
    http.expectOne(request => request.url.endsWith('/api/admin/reflectors')).flush([]);
    http.expectOne(request => request.url.endsWith('/api/admin/echolink-bridge')).flush({ reflectorId: '', available: false, running: false });
    fixture.detectChanges();
    expect(fixture.nativeElement.querySelector('h1')?.textContent).toContain('Reflectores YSF propios');
    expect(fixture.nativeElement.textContent).not.toContain('Sitios configurados');
    expect(fixture.nativeElement.querySelector('#reflector-site')).toBeNull();
    expect(fixture.nativeElement.querySelector('app-reflector-admin')).not.toBeNull();
    fixture.destroy();
    http.verify();
  });

  it('shows only the reflectors of the site selected on the dashboard', async () => {
    await TestBed.configureTestingModule({
      imports: [SiteAdminComponent],
      providers: [provideRouter([]), provideHttpClient(), provideHttpClientTesting(),
        { provide: ActivatedRoute, useValue: { snapshot: {
          data: { section: 'reflectors' }, queryParamMap: convertToParamMap({ site: 'remote' })
        } } }]
    }).compileComponents();
    const fixture = TestBed.createComponent(SiteAdminComponent);
    const http = TestBed.inject(HttpTestingController);
    fixture.detectChanges();
    http.expectOne(request => request.url.endsWith('/api/admin/profiles'))
      .flush([{ id: 'remote', name: 'Amerinet', visible: true }]);
    http.expectOne(request => request.url.endsWith('/api/admin/settings'))
      .flush({ title: 'Local', subtitle: '', dvSwitchTitle: 'Actividad' });
    fixture.detectChanges();
    http.expectOne(request => request.url.endsWith('/api/profiles/remote/reflectors')).flush([{
      id: '0123456789ab', name: 'US Amerinet', description: '', number: 1, port: 42000,
      enabled: true, bridgeGroup: '', txTimeout: 180, checkCallsign: true, running: true
    }]);
    fixture.detectChanges();
    expect(fixture.nativeElement.querySelector('h1')?.textContent).toContain('Reflectores YSF de Amerinet');
    expect(fixture.nativeElement.textContent).toContain('US Amerinet');
    fixture.destroy();
    http.verify();
  });
});
