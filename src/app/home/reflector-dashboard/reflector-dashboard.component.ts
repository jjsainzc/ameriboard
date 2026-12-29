import { DatePipe } from '@angular/common';
import { HttpClient, HttpErrorResponse, HttpHeaders } from '@angular/common/http';
import { DOCUMENT } from '@angular/common';
import { Component, computed, DestroyRef, ElementRef, inject, OnInit, signal, viewChild, viewChildren } from '@angular/core';
import { takeUntilDestroyed, toSignal } from '@angular/core/rxjs-interop';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { Subscription } from 'rxjs';
import { ReflectorService, SiteProfile } from '../../core/services/reflector.service';
import { EchoLinkStation, YsfActivity, YsfStation } from '../../core/models/reflector.model';
import { TablePagination, TablePaginationComponent } from '../../shared/table-pagination/table-pagination.component';
import { ListenLiveComponent } from '../../shared/listen-live/listen-live.component';
import { OwnReflectorComponent } from '../own-reflector/own-reflector.component';
import { ReflectorAdminComponent } from '../reflector-admin/reflector-admin.component';

interface EchoLinkPermanentConnection {
  target: string;
  state: 'comprobando' | 'conectado' | 'esperando' | 'error';
  attempts: number;
  lastAttempt?: string;
  lastResult?: string;
  lastConnected?: string;
}

interface EchoLinkNodeSearchEntry {
  nodo: number;
  indicativo: string;
  ubicacion: string;
  tipo: string;
}

@Component({
  selector: 'app-reflector-dashboard',
  imports: [RouterLink, DatePipe, ReactiveFormsModule, TablePaginationComponent, ListenLiveComponent, OwnReflectorComponent, ReflectorAdminComponent],
  templateUrl: './reflector-dashboard.component.html',
  styleUrl: './reflector-dashboard.components.scss',
  host: { '(document:click)': 'closeMenusOnOutsideClick($event)' }
})
export class ReflectorDashboardComponent implements OnInit {
  private readonly reflectorService = inject(ReflectorService);
  private readonly destroyRef = inject(DestroyRef);
  private readonly http = inject(HttpClient);
  private readonly document = inject(DOCUMENT);
  private readonly fb = inject(FormBuilder).nonNullable;
  private readonly base = (this.document.querySelector('base')?.getAttribute('href') ?? '/').replace(/\/$/, '');
  private readonly headers = new HttpHeaders({ 'X-Ameriboard-Request': '1' });
  private readonly dropdownMenus = viewChildren<ElementRef<HTMLDetailsElement>>('dropdownMenu');
  private readonly actionDialog = viewChild<ElementRef<HTMLDialogElement>>('actionDialog');
  private nodeSearchRequest?: Subscription;

  readonly data = this.reflectorService.data;
  readonly error = this.reflectorService.error;
  readonly loading = this.reflectorService.loading;
  readonly ysfConnectedCount = computed(() => {
    const data = this.data();
    return (data?.ysfAvailable ? data.ysfConnected.length : 0)
      + (data?.pysfReflector.available ? data.pysfReflector.connected.length : 0)
      + (data?.ownReflectors ?? []).reduce((total, item) => total + item.connected.length, 0);
  });
  readonly profiles = signal<SiteProfile[]>([]);
  readonly profilesError = signal('');
  readonly echolinkAdmin = signal(false);
  readonly adminSetupRequired = signal<boolean | null>(null);
  readonly adminBusy = signal(false);
  readonly adminError = signal('');
  readonly adminPasswordVisible = signal(false);
  readonly adminForm = this.fb.group({
    password: ['', [Validators.required, Validators.maxLength(72)]],
    confirm: ['']
  });
  readonly adminFormStatus = toSignal(this.adminForm.statusChanges, { initialValue: this.adminForm.status });
  readonly echolinkActionBusy = signal(false);
  readonly pendingEchoLinkAction = signal<{ action: 'connect' | 'disconnect'; callsign: string } | null>(null);
  readonly pendingPermanentConnections = signal<{ profileId: string; callsign: string }[]>([]);
  readonly echolinkActionNotice = signal('');
  readonly echolinkActionError = signal('');
  readonly selectedProfileId = signal('');
  readonly actionDialogStation = signal('');
  readonly actionDialogAction = signal('');
  readonly actionDialogInput = signal('');
  readonly commandOutput = signal('');
  readonly actionDialogIp = signal('');
  readonly actionDialogPermanent = signal(false);
  readonly bannedStations = signal<string[]>([]);
  readonly pendingRetries = signal<EchoLinkPermanentConnection[]>([]);
  readonly nodeSearchBusy = signal(false);
  readonly nodeSearchError = signal('');
  readonly nodeSearchDone = signal(false);
  readonly nodeSearchTruncated = signal(false);
  readonly nodeSearchResults = signal<EchoLinkNodeSearchEntry[]>([]);
  readonly ysfConnectedPages = new TablePagination(computed(() =>
    this.ysfStationRows(this.data()?.ysfConnected ?? [], this.data()?.ysfGatewayActivity ?? this.data()?.ysfLastHeard ?? [])
  ));
  readonly ysfLastHeardPages = new TablePagination(computed(() => this.data()?.ysfLastHeard ?? []));
  readonly pysfConnectedPages = new TablePagination(computed(() =>
    this.ysfStationRows(
      this.data()?.pysfReflector?.connected ?? [],
      this.data()?.pysfReflector?.gatewayActivity ?? this.data()?.pysfReflector?.lastHeard ?? []
    )
  ));
  readonly pysfLastHeardPages = new TablePagination(computed(() => this.data()?.pysfReflector?.lastHeard ?? []));
  readonly nxdnConnectedPages = new TablePagination(computed(() =>
    this.sortStationsByActivity(
      this.data()?.nxdnReflector?.connected ?? [],
      this.data()?.nxdnReflector?.lastHeard ?? []
    )
  ));
  readonly nxdnLastHeardPages = new TablePagination(computed(() => this.data()?.nxdnReflector?.lastHeard ?? []));
  readonly echolinkConnectedPages = new TablePagination(computed(() => this.data()?.echolinkConnected ?? []));
  readonly pendingEchoLinkStationVisible = computed(() =>
    this.echolinkConnectedPages.rows().some(station => this.pendingStationAction(station.user) !== null)
  );
  readonly visiblePendingPermanentConnections = computed(() => {
    const profileId = this.selectedProfileId();
    const connected = new Set((this.data()?.echolinkConnected ?? [])
      .map(station => station.user.trim().toUpperCase()));
    return this.pendingPermanentConnections().filter(connection =>
      connection.profileId === profileId && !connected.has(connection.callsign.toUpperCase())
    );
  });
  readonly echolinkLastHeardPages = new TablePagination(computed(() => this.data()?.echolinkLastHeard ?? []), station => [
    station.callsign, station.node ?? '', station.duration, station.disconnectedAt,
    new DatePipe('en-US').transform(station.disconnectedAt, 'dd/MM/yyyy HH:mm:ss') ?? ''
  ]);
  readonly dvSwitchPages = new TablePagination(computed(() => this.data()?.dvSwitchLastHeard ?? []), undefined, true);
  readonly echolinkAttributes = [
    { code: 'A', meaning: 'Sesión iniciada como administrador.' },
    { code: 'a', meaning: 'Códec ADPCM.' },
    { code: 'B', meaning: 'Conferencia theBridge enlazada.' },
    { code: 'C', meaning: 'Conferencia enlazada distinta de theBridge.' },
    { code: 'c', meaning: 'Texto del chat suprimido.' },
    { code: 'F', meaning: 'Reproduciendo un archivo mediante .play o .test.' },
    { code: 'f', meaning: 'Conexión full dúplex.' },
    { code: 'I', meaning: 'El usuario está aislado (no participa en la conferencia)' },
    { code: 'K', meaning: 'Expulsado.' },
    { code: 'L', meaning: 'Oyente pasivo.' },
    { code: 'M', meaning: 'Audio y texto silenciados.' },
    { code: 'm', meaning: 'Audio silenciado.' },
    { code: 'P', meaning: 'Conexión permanente mediante .connect.' },
    { code: 'R', meaning: 'Solo recepción (monitoreado).' },
    { code: 'S', meaning: 'Sesión iniciada como operador del sistema (sysop).' },
    { code: 'T', meaning: 'Transmitiendo en este momento.' },
    { code: 'u', meaning: 'Códec uLaw.' },
    { code: 'x', meaning: 'Actualmente inactivo en la conferencia.' },
    { code: '*', meaning: 'Usa el protocolo Asterisk.' },
    { code: '0', meaning: 'Usa el protocolo Speak Freely.' },
    { code: '1', meaning: 'Usa el protocolo RTP.' },
    { code: '!', meaning: 'Versión antigua de theBridge que envía paquetes SDES con una extensión privada "txt".' }
  ];

  private ysfStationRows(stations: YsfStation[], activities: YsfActivity[]): YsfStation[] {
    const normalize = (value: string): string => value.trim().toUpperCase();
    const rows: { station: YsfStation; activityIndex: number; priority: number }[] = [];
    const matched = new Set<number>();
    const seen = new Set<string>();

    activities.forEach((activity, activityIndex) => {
      const gateway = normalize(activity.gateway);
      const source = normalize(activity.callsign);
      if (!source || source === '—') return;
      const candidates = stations.map((station, index) => {
        const callsign = normalize(station.callsign);
        const priority = gateway && gateway !== '—'
          ? callsign === `${gateway}-DVS` ? 0 : callsign === gateway ? 1 : -1
          : callsign === source ? 2 : -1;
        return { index, priority };
      }).filter(candidate => candidate.priority >= 0);
      if (!candidates.length) return;
      const best = Math.min(...candidates.map(candidate => candidate.priority));
      const matches = candidates.filter(candidate => candidate.priority === best);
      if (matches.length !== 1) return;
      const stationIndex = matches[0].index;
      const key = `${stationIndex}\0${source}`;
      if (seen.has(key)) return;
      seen.add(key);
      matched.add(stationIndex);
      const station = stations[stationIndex];
      rows.push({
        station: { ...station, lastCallsign: activity.callsign, lastActivity: activity.rxTime || station.lastActivity || station.since },
        activityIndex, priority: best
      });
    });

    stations.forEach((station, index) => {
      if (matched.has(index)) return;
      const callsign = normalize(station.callsign);
      let activityIndex = Number.MAX_SAFE_INTEGER;
      let priority = Number.MAX_SAFE_INTEGER;
      activities.some((activity, i) => {
        const gateway = normalize(activity.gateway);
        const source = normalize(activity.callsign);
        const match = gateway && gateway !== '—' && callsign === `${gateway}-DVS` ? 0
          : gateway && gateway !== '—' && callsign === gateway ? 1
          : callsign === source ? 2 : -1;
        if (match < 0) return false;
        activityIndex = i;
        priority = match;
        return true;
      });
      rows.push({ station, activityIndex, priority });
    });
    return rows.sort((a, b) => a.activityIndex - b.activityIndex ||
      a.priority - b.priority ||
      normalize(a.station.callsign).localeCompare(normalize(b.station.callsign))).map(row => row.station);
  }

  private sortStationsByActivity(stations: YsfStation[], activities: YsfActivity[]): YsfStation[] {
    const normalize = (value: string): string => value.trim().toUpperCase();
    const lastCallsigns = new Map<number, string>();
    for (const activity of activities) {
      const gateway = normalize(activity.gateway);
      const source = normalize(activity.callsign);
      const candidates = stations.map((station, index) => {
        const callsign = normalize(station.callsign);
        const priority = gateway && gateway !== '—'
          ? callsign === `${gateway}-DVS` ? 0 : callsign === gateway ? 1 : -1
          : callsign === source ? 2 : -1;
        return { index, priority };
      }).filter(candidate => candidate.priority >= 0);
      if (!candidates.length) continue;
      const best = Math.min(...candidates.map(candidate => candidate.priority));
      const matches = candidates.filter(candidate => candidate.priority === best);
      if (matches.length === 1 && !lastCallsigns.has(matches[0].index)) {
        lastCallsigns.set(matches[0].index, activity.callsign);
      }
    }
    const ordered = stations.map((station, stationIndex) => {
      const callsign = normalize(station.callsign);
      let activityIndex = -1;
      let activityPriority = Number.MAX_SAFE_INTEGER;

      activities.forEach((activity, index) => {
        const activityCallsign = normalize(activity.callsign);
        const gateway = normalize(activity.gateway);
        const hasGateway = gateway !== '' && gateway !== '—';
        const isCallsignMatch = activityCallsign === callsign;
        // YSF logs can omit the "-DVS" suffix used by a connected bridge.
        const isDvsGatewayAlias = hasGateway && callsign === `${gateway}-DVS`;
        const isGatewayMatch = hasGateway && gateway === callsign;
        const priority = isDvsGatewayAlias ? 0 : isGatewayMatch ? 1 : isCallsignMatch ? 2 : -1;
        if (priority >= 0 && (activityIndex < 0 || index < activityIndex)) {
          activityIndex = index;
          activityPriority = priority;
        } else if (index === activityIndex && priority >= 0) {
          activityPriority = Math.min(activityPriority, priority);
        }
      });

      const activity = activityIndex >= 0 ? activities[activityIndex] : undefined;
      return {
        station: {
          ...station,
          lastCallsign: lastCallsigns.get(stationIndex),
          lastActivity: activity?.rxTime || station.lastActivity || station.since
        },
        callsign,
        activityIndex,
        activityPriority
      };
    });

    return ordered.sort((a, b) => {
      if (a.activityIndex !== b.activityIndex) {
        if (a.activityIndex < 0) { return 1; }
        if (b.activityIndex < 0) { return -1; }
        return a.activityIndex - b.activityIndex;
      }
      if (a.activityPriority !== b.activityPriority) {
        return a.activityPriority - b.activityPriority;
      }
      return a.callsign.localeCompare(b.callsign);
    }).map(entry => entry.station);
  }

  ngOnInit(): void {
    // Conserva el sitio elegido al volver desde las páginas de administración.
    this.selectedProfileId.set(this.reflectorService.currentProfile());
    this.reflectorService.selectProfile(this.selectedProfileId());
    this.reflectorService.pollStatus(5000).pipe(takeUntilDestroyed(this.destroyRef)).subscribe(status => {
      if (this.actionDialogAction() === 'retry-list' && this.actionDialog()?.nativeElement.open) {
        this.loadPendingRetries();
      }
      if (!status) { return; }
      const connected = new Set(status.echolinkConnected.map(station => station.user.trim().toUpperCase()));
      const profileId = this.selectedProfileId();
      this.pendingPermanentConnections.update(pending => pending.filter(connection =>
        connection.profileId !== profileId || !connected.has(connection.callsign.toUpperCase())
      ));
    });
    this.reflectorService.getProfiles().pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: profiles => {
        this.profiles.set(profiles);
        const profileId = this.selectedProfileId();
        if (profileId && !profiles.some(profile => profile.id === profileId)) {
          this.selectedProfileId.set('');
          this.reflectorService.selectProfile('');
        }
      },
      error: () => this.profilesError.set('No se pudo cargar la lista de sitios; el dashboard local sigue disponible.')
    });
    this.http.get(`${this.base}/api/admin/profiles`).pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: () => this.echolinkAdmin.set(true),
      error: () => this.echolinkAdmin.set(false)
    });
  }

  selectProfile(event: Event): void {
    this.clearNodeSearch();
    for (const pagination of [this.ysfConnectedPages, this.ysfLastHeardPages, this.echolinkConnectedPages,
      this.echolinkLastHeardPages, this.pysfConnectedPages, this.pysfLastHeardPages,
      this.nxdnConnectedPages, this.nxdnLastHeardPages, this.dvSwitchPages]) {
      pagination.reset();
    }
    const profileId = (event.target as HTMLSelectElement).value;
    this.selectedProfileId.set(profileId);
    this.echolinkActionError.set('');
    this.echolinkActionNotice.set('');
    this.bannedStations.set([]);
    this.pendingRetries.set([]);
    this.reflectorService.selectProfile(profileId);
  }

  refresh(): void {
    this.reflectorService.refresh();
  }

  closeMenusOnOutsideClick(event: MouseEvent): void {
    if (event.target instanceof Node) {
      for (const menu of this.dropdownMenus()) {
        if (!menu.nativeElement.contains(event.target)) { menu.nativeElement.open = false; }
      }
    }
  }

  openAdminLogin(dialog: HTMLDialogElement): void {
    this.adminForm.reset();
    this.adminPasswordVisible.set(false);
    this.adminError.set('');
    this.adminSetupRequired.set(null);
    dialog.showModal();
    this.http.get<{ required: boolean }>(`${this.base}/api/admin/setup`)
      .pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
        next: result => this.adminSetupRequired.set(result.required),
        error: () => this.adminError.set('No se pudo consultar la configuración del administrador.')
      });
  }

  closeAdminLogin(dialog: HTMLDialogElement): void {
    this.adminForm.reset();
    this.adminPasswordVisible.set(false);
    this.adminError.set('');
    dialog.close();
  }

  toggleAdminPasswordVisibility(): void {
    this.adminPasswordVisible.update(visible => !visible);
    this.adminError.set('');
  }

  cancelAdminDialog(event: Event): void {
    if (this.adminBusy()) {
      event.preventDefault();
      return;
    }
    this.adminForm.reset();
    this.adminPasswordVisible.set(false);
    this.adminError.set('');
  }

  submitAdminLogin(dialog: HTMLDialogElement): void {
    const setup = this.adminSetupRequired();
    const { password, confirm } = this.adminForm.getRawValue();
    if (this.adminBusy() || setup === null || this.adminForm.invalid) { return; }
    if (setup && (password.length < 8 || (!this.adminPasswordVisible() && password !== confirm))) {
      this.adminError.set('La contraseña debe tener al menos 8 caracteres y coincidir con la confirmación.');
      return;
    }
    this.adminBusy.set(true);
    this.adminError.set('');
    this.http.post(`${this.base}/api/admin/${setup ? 'setup' : 'login'}`, { password }, { headers: this.headers })
      .pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
        next: () => {
          this.adminBusy.set(false);
          this.echolinkAdmin.set(true);
          this.closeAdminLogin(dialog);
          this.loadProfiles();
        },
        error: error => {
          this.adminBusy.set(false);
          this.adminError.set(this.actionErrorMessage(error, 'No se pudo iniciar sesión. Revisa la contraseña.'));
        }
      });
  }

  logoutAdmin(): void {
    if (this.adminBusy()) { return; }
    this.adminBusy.set(true);
    this.adminError.set('');
    this.http.post(`${this.base}/api/admin/logout`, {}, { headers: this.headers })
      .pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
        next: () => {
          this.adminBusy.set(false);
          this.echolinkAdmin.set(false);
          this.selectedProfileId.set('');
          this.reflectorService.selectProfile('');
          this.loadProfiles();
        },
        error: error => {
          this.adminBusy.set(false);
          if (this.handleExpiredAdmin(error)) { return; }
          this.adminError.set(this.actionErrorMessage(error, 'No se pudo cerrar la sesión.'));
        }
      });
  }

  private loadProfiles(): void {
    this.reflectorService.getProfiles().pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: profiles => { this.profiles.set(profiles); this.profilesError.set(''); },
      error: () => this.profilesError.set('No se pudo cargar la lista de sitios; el dashboard local sigue disponible.')
    });
  }

  echolinkMute(station: EchoLinkStation, muted: boolean): void {
    this.executeEchoLinkAction(muted ? 'unmute' : 'mute', station.user);
  }

  echolinkDisconnect(station: EchoLinkStation): void {
    this.executeEchoLinkAction('disconnect', station.user);
  }

  openEchoLinkAction(dialog: HTMLDialogElement, action: string, station: string = ''): void {
    for (const menu of this.dropdownMenus()) { menu.nativeElement.open = false; }
    this.clearNodeSearch();
    this.actionDialogAction.set(action);
    this.actionDialogStation.set(station);
    this.actionDialogInput.set(action === 'ban' ? station : '');
    this.commandOutput.set('');
    this.actionDialogIp.set('');
    this.actionDialogPermanent.set(false);
    this.echolinkActionError.set('');
    this.echolinkActionNotice.set('');
    if (!dialog.open) { dialog.showModal(); }
    if (action === 'ban-list') { this.loadBannedStations(); }
    if (action === 'retry-list') {
      this.pendingRetries.set([]);
      this.loadPendingRetries();
    }
  }

  submitEchoLinkAction(dialog: HTMLDialogElement): void {
    const action = this.actionDialogAction();
    const station = this.actionDialogStation();
    const body: Record<string, string | boolean> = { action };
    if (action === 'connect') {
      body['callsign'] = normalizeEchoLinkDestination(this.actionDialogInput());
      body['permanent'] = this.actionDialogPermanent();
    } else if (action === 'ban') {
      body['callsign'] = normalizeEchoLinkDestination(this.actionDialogInput());
      body['ip'] = this.actionDialogIp();
    } else if (action === 'disconnect') {
      body['callsign'] = station;
    } else if (action === 'message') {
      body['message'] = this.actionDialogInput();
    } else if (action === 'command') {
      body['command'] = this.actionDialogInput();
    }
    this.executeEchoLinkAction(action, String(body['callsign'] ?? ''), body, dialog);
  }

  normalizeActionDestination(): void {
    this.actionDialogInput.update(normalizeEchoLinkDestination);
  }

  setActionDialogInput(value: string): void {
    if (this.actionDialogAction() === 'connect') { this.clearNodeSearch(); }
    this.actionDialogInput.set(value);
  }

  clearNodeSearch(): void {
    this.nodeSearchRequest?.unsubscribe();
    this.nodeSearchRequest = undefined;
    this.nodeSearchBusy.set(false);
    this.nodeSearchError.set('');
    this.nodeSearchDone.set(false);
    this.nodeSearchTruncated.set(false);
    this.nodeSearchResults.set([]);
  }

  searchEchoLinkNodes(event?: Event): void {
    event?.preventDefault();
    const query = this.actionDialogInput().trim();
    if (!query || this.nodeSearchBusy()) { return; }
    this.clearNodeSearch();
    this.nodeSearchBusy.set(true);
    this.nodeSearchRequest = this.http.post<{ output: string }>(
      this.echoLinkActionUrl(this.selectedProfileId()), { action: 'node-search', query }, { headers: this.headers }
    ).pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: response => {
        this.nodeSearchBusy.set(false);
        try {
          const result: unknown = JSON.parse(response.output);
          if (!isEchoLinkNodeSearchResult(result)) { throw new Error('Respuesta inválida'); }
          this.nodeSearchResults.set(result.entries);
          this.nodeSearchTruncated.set(result.truncated);
          this.nodeSearchDone.set(true);
        } catch {
          this.nodeSearchError.set('No se pudo interpretar el catálogo de nodos EchoLink.');
        }
      },
      error: error => {
        this.nodeSearchBusy.set(false);
        if (this.handleExpiredAdmin(error)) { return; }
        this.nodeSearchError.set(this.actionErrorMessage(error, 'No se pudo buscar en el catálogo de nodos EchoLink.'));
      }
    });
  }

  selectEchoLinkNode(entry: EchoLinkNodeSearchEntry): void {
    this.actionDialogInput.set(String(entry.nodo));
    this.clearNodeSearch();
  }

  private executeEchoLinkAction(action: string, callsign: string = '', body?: Record<string, string | boolean>, dialog?: HTMLDialogElement): void {
    if (this.echolinkActionBusy()) { return; }
    callsign = normalizeEchoLinkDestination(callsign);
    this.echolinkActionBusy.set(true);
    if (action === 'connect' || action === 'disconnect') {
      this.pendingEchoLinkAction.set({ action, callsign: callsign.trim() });
      if (action === 'connect') { dialog?.close(); }
    }
    this.echolinkActionNotice.set('');
    this.echolinkActionError.set('');
    if (action === 'command') { this.commandOutput.set(''); }
    const profileId = this.selectedProfileId();
    const url = this.echoLinkActionUrl(profileId);
    const payload = body ?? { action, callsign };
    this.http.post<{ output?: string }>(url, payload, { headers: this.headers })
      .pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
        next: response => {
          this.echolinkActionBusy.set(false);
          if (action === 'connect' && body?.['permanent'] === true && callsign.trim()
            && response.output?.includes('programada en segundo plano')) {
            this.pendingPermanentConnections.update(pending => [
              ...pending.filter(connection =>
                connection.profileId !== profileId || connection.callsign.toUpperCase() !== callsign.trim().toUpperCase()
              ),
              { profileId, callsign: callsign.trim() }
            ]);
          }
          if (action === 'retry-cancel' || action === 'disconnect') {
            this.pendingPermanentConnections.update(pending => pending.filter(connection =>
              connection.profileId !== profileId || connection.callsign.toUpperCase() !== callsign.trim().toUpperCase()
            ));
          }
          this.pendingEchoLinkAction.set(null);
          if (action === 'connect' || action === 'disconnect') {
            this.echolinkActionNotice.set(action === 'connect' && body?.['permanent'] === true
              ? response.output ?? '' : '');
          } else if (action === 'command') {
            this.commandOutput.set(formatEchoLinkActionOutput(response.output ?? '') || 'El comando no devolvió resultados.');
          } else {
            this.echolinkActionNotice.set(formatEchoLinkActionOutput(response.output ?? '') || 'Acción ejecutada.');
          }
          if (action === 'unban') {
            this.loadBannedStations();
          } else if (action === 'retry-cancel') {
            this.loadPendingRetries();
          } else {
            if (action !== 'connect' && action !== 'command') { dialog?.close(); }
          }
          this.reflectorService.refresh();
        },
        error: error => {
          this.echolinkActionBusy.set(false);
          this.pendingEchoLinkAction.set(null);
          if (this.handleExpiredAdmin(error)) { return; }
          this.echolinkActionError.set(this.actionErrorMessage(error, 'No se pudo ejecutar la acción de EchoLink.'));
          if (action === 'command' && error instanceof HttpErrorResponse && typeof error.error?.output === 'string') {
            this.commandOutput.set(formatEchoLinkActionOutput(error.error.output));
          }
        }
      });
  }

  pendingStationAction(callsign: string): 'connect' | 'disconnect' | null {
    const pending = this.pendingEchoLinkAction();
    return pending && pending.callsign.toUpperCase() === callsign.trim().toUpperCase() ? pending.action : null;
  }

  unbanStation(callsign: string): void {
    this.executeEchoLinkAction('unban', callsign);
  }

  private loadBannedStations(): void {
    if (this.echolinkActionBusy()) { return; }
    this.echolinkActionBusy.set(true);
    this.bannedStations.set([]);
    const profileId = this.selectedProfileId();
    this.http.post<{ output: string }>(this.echoLinkActionUrl(profileId), { action: 'ban-list' }, { headers: this.headers })
      .pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
        next: response => {
          this.echolinkActionBusy.set(false);
          if (profileId !== this.selectedProfileId()) { return; }
          try {
            this.bannedStations.set(parseBannedStations(response.output));
            this.echolinkActionError.set('');
          } catch {
            this.echolinkActionError.set('No se pudo interpretar la lista de baneados. Revisa los registros del servidor.');
          }
        },
        error: error => {
          this.echolinkActionBusy.set(false);
          if (this.handleExpiredAdmin(error)) { return; }
          this.echolinkActionError.set(this.actionErrorMessage(error, 'No se pudo consultar la lista de baneados.'));
        }
      });
  }

  cancelRetry(target: string): void {
    this.executeEchoLinkAction('retry-cancel', target);
  }

  loadPendingRetries(): void {
    if (this.echolinkActionBusy()) { return; }
    this.echolinkActionBusy.set(true);
    const profileId = this.selectedProfileId();
    this.http.post<{ output: string }>(this.echoLinkActionUrl(profileId), { action: 'permanent-list' }, { headers: this.headers })
      .pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
        next: response => {
          this.echolinkActionBusy.set(false);
          if (profileId !== this.selectedProfileId()) { return; }
          try {
            const entries: unknown = JSON.parse(response.output);
            if (!Array.isArray(entries) || !entries.every(isEchoLinkPermanentConnection)) {
              throw new Error('Respuesta inválida');
            }
            this.pendingRetries.set(entries.map(entry => ({ ...entry, target: normalizeEchoLinkDestination(entry.target) })));
            this.echolinkActionError.set('');
          } catch {
            this.echolinkActionError.set('No se pudo interpretar la lista de conexiones permanentes.');
          }
        },
        error: error => {
          this.echolinkActionBusy.set(false);
          if (this.handleExpiredAdmin(error)) { return; }
          this.echolinkActionError.set(this.actionErrorMessage(error, 'No se pudieron consultar las conexiones permanentes.'));
        }
      });
  }

  private echoLinkActionUrl(profileId: string): string {
    return profileId
      ? `${this.base}/api/profiles/${encodeURIComponent(profileId)}/echolink/action`
      : `${this.base}/api/admin/echolink/action`;
  }

  private handleExpiredAdmin(error: unknown): boolean {
    if (!(error instanceof HttpErrorResponse) || error.status !== 401) { return false; }
    this.echolinkAdmin.set(false);
    this.selectedProfileId.set('');
    this.adminError.set('La sesión de administrador terminó. Inicia sesión nuevamente.');
    this.reflectorService.selectProfile('');
    this.loadProfiles();
    return true;
  }

  private actionErrorMessage(error: unknown, fallback: string): string {
    return error instanceof HttpErrorResponse && typeof error.error?.message === 'string'
      ? error.error.message : fallback;
  }
}

function normalizeEchoLinkDestination(value: string): string {
  const destination = value.trim();
  return /^(?:\*[A-Za-z0-9_-]+\*|[A-Za-z0-9_-]+(?:\/[A-Za-z0-9_-]+)?)$/.test(destination)
    ? destination.toUpperCase() : destination;
}

function isEchoLinkNodeSearchResult(value: unknown): value is { entries: EchoLinkNodeSearchEntry[]; truncated: boolean } {
  if (typeof value !== 'object' || value === null) { return false; }
  const result = value as Record<string, unknown>;
  return typeof result['truncated'] === 'boolean' && Array.isArray(result['entries']) &&
    result['entries'].every((item: unknown) => {
      if (typeof item !== 'object' || item === null) { return false; }
      const entry = item as Record<string, unknown>;
      return typeof entry['nodo'] === 'number' && Number.isSafeInteger(entry['nodo']) && entry['nodo'] > 0 &&
        typeof entry['indicativo'] === 'string' && typeof entry['ubicacion'] === 'string' && typeof entry['tipo'] === 'string';
    });
}

function formatEchoLinkActionOutput(output: string): string {
  const lines = output.trim().split(/\r\n|\r|\n/);
  if (/^tlbcmd version\b/i.test(lines[0]?.trim() ?? '')) { lines.shift(); }
  if (lines[0]?.trim() === '0') { lines.shift(); }
  return lines.join('\n').trim();
}

function isEchoLinkPermanentConnection(value: unknown): value is EchoLinkPermanentConnection {
  if (typeof value !== 'object' || value === null) { return false; }
  const entry = value as Record<string, unknown>;
  return typeof entry['target'] === 'string' &&
    typeof entry['state'] === 'string' &&
    ['comprobando', 'conectado', 'esperando', 'error'].includes(entry['state']) &&
    typeof entry['attempts'] === 'number' && Number.isInteger(entry['attempts']) && entry['attempts'] >= 0 &&
    ['lastAttempt', 'lastResult', 'lastConnected'].every(key => entry[key] === undefined || typeof entry[key] === 'string');
}

export function parseBannedStations(output: string): string[] {
  const lines = output.split(/\r\n|\r|\n/).map(line => line.trim()).filter(Boolean);
  if (lines.some(line => /^the banned list is empty\.$/i.test(line))) { return []; }
  const start = lines.findIndex(line => /^banned users:$/i.test(line));
  if (start < 0) { throw new Error('Formato de lista desconocido'); }
  const stations = lines.slice(start + 1).map(line => {
    const match = /^([A-Za-z0-9*][A-Za-z0-9*./_-]*)\s+.+$/.exec(line);
    if (!match) { throw new Error('Entrada de lista inválida'); }
    return normalizeEchoLinkDestination(match[1]);
  });
  if (!stations.length) { throw new Error('Lista incompleta'); }
  return stations;
}
