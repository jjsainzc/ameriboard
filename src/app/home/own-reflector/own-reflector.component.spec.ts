import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { OwnReflectorComponent } from './own-reflector.component';

describe('OwnReflectorComponent', () => {
  it('lets only administrators moderate, through the selected profile', async () => {
    await TestBed.configureTestingModule({
      imports: [OwnReflectorComponent],
      providers: [provideHttpClient(), provideHttpClientTesting()]
    }).compileComponents();
    const fixture = TestBed.createComponent(OwnReflectorComponent);
    const http = TestBed.inject(HttpTestingController);
    fixture.componentRef.setInput('reflector', {
      id: 'abc', name: 'Sala', description: '', number: '12345', port: 42002, running: false, lastHeard: [],
      connected: [{ callsign: 'HC1AAA', ip: '192.0.2.1', address: '192.0.2.1:4000', since: '', muted: false }]
    });
    fixture.detectChanges();
    expect(fixture.nativeElement.querySelector('button.icon-action')).toBeNull();
    http.expectNone(() => true);

    fixture.componentRef.setInput('isAdmin', true);
    fixture.componentRef.setInput('profileId', 'remote');
    fixture.detectChanges();
    const url = '/api/profiles/remote/reflectors/abc/action';
    const rules = http.expectOne(request => request.url.endsWith(url));
    expect(rules.request.body).toEqual({ action: 'rules' });
    rules.flush({ muted: [], banned: ['192.0.2.9'], kicked: [] });
    fixture.detectChanges();

    (fixture.nativeElement.querySelector('button[aria-label="Silenciar HC1AAA"]') as HTMLButtonElement).click();
    const mute = http.expectOne(request => request.url.endsWith(url));
    expect(mute.request.body).toEqual({ action: 'mute', callsign: 'HC1AAA' });
    mute.flush({ muted: ['HC1AAA'], banned: ['192.0.2.9'], kicked: [] });

    fixture.componentInstance.unban('192.0.2.9');
    const unban = http.expectOne(request => request.url.endsWith(url));
    expect(unban.request.body).toEqual({ action: 'unban', ip: '192.0.2.9' });
    unban.flush({ muted: ['HC1AAA'], banned: [], kicked: [] });
    http.verify();
  });
});
