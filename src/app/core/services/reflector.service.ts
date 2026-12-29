import { Injectable, inject, signal, DestroyRef } from '@angular/core';
import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { DOCUMENT } from '@angular/common';
import { BehaviorSubject, Subject, Observable, interval, merge, switchMap, exhaustMap, startWith, catchError, of, tap, map, shareReplay } from 'rxjs';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { ReflectorDashboardData, YsfStation, YsfActivity, DmrActivity, DVSwitchActivity, DVSwitchBridge, EchoLinkStation, EchoLinkLastHeard, OwnReflector } from '../models/reflector.model';

export const DEFAULT_NXDN_TITLE = 'Estaciones o gateways conectados NXDN';
export const DEFAULT_ECHOLINK_TITLE = 'EchoLink conectado';
export interface MonitoringOptions {
  ysf: boolean;
  nxdn: boolean;
  echolink: boolean;
  dvSwitch: boolean;
}

export const DEFAULT_MONITORING: MonitoringOptions = { ysf: true, nxdn: true, echolink: true, dvSwitch: true };

export function normalizeNXDNTitle(title: string | null | undefined): string {
  const value = title?.trim();
  return !value || value === 'Últimos escuchados NXDN' ? DEFAULT_NXDN_TITLE : value;
}

function stationType(type: string, ip: string): string {
  const address = ip.trim().toLowerCase();
  return type?.trim().toLowerCase() === 'puente' || address === 'localhost' || address.startsWith('127.') ||
    address === '::1' || address.startsWith('[::1]:') ? 'Puente' : 'Estación';
}

type BackendYSFActivity = { callsign: string; duration: string; ago: string; rxTime?: string; target?: string; gateway?: string };

function mapYSFActivity(tx: BackendYSFActivity): YsfActivity {
  return {
    time: tx.ago, rxTime: tx.rxTime, callsign: tx.callsign.toUpperCase(),
    target: tx.target || '—', gateway: tx.gateway || '—', duration: tx.duration, loss: '—'
  };
}

/** Forma devuelta por DashboardStatusResponse. */
interface BackendStatusRaw {
  header: {
    title: string;
    subtitle: string;
    badge: string;
    localBridgeStatus: string;
    lastUpdate: string;
  };
  stats: {
    ysfConnectedNow: number;
    ysfTx24h: number;
    dmrTx24h: number;
    dvSwitchTx24h?: number;
    stations24h: number;
  };
  dvSwitchTitle?: string | null;
  nxdnTitle?: string | null;
  echolinkTitle?: string | null;
  nxdnReflector?: {
    available?: boolean;
    tg?: string;
    port?: string;
    connected?: Array<{ callsign: string; ip: string; type: string; since: string; lastActivity?: string }> | null;
    lastHeard?: Array<{ callsign: string; duration: string; ago: string; rxTime?: string; target?: string; gateway?: string }> | null;
  } | null;
  dvSwitchBridges?: DVSwitchBridge[] | null;
  ownReflectors?: OwnReflector[] | null;
  ysfReflectorInfo?: { available?: boolean; id?: string; name?: string; description?: string; port?: string } | null;
  pysfReflector?: {
    available?: boolean;
    id?: string;
    name?: string;
    description?: string;
    port?: string;
    connected?: Array<{ callsign: string; ip: string; type: string; since: string; lastActivity?: string }> | null;
    lastHeard?: Array<{ callsign: string; duration: string; ago: string; rxTime?: string; target?: string; gateway?: string }> | null;
    gatewayActivity?: BackendYSFActivity[] | null;
  } | null;
  ysfLastTx?: Array<{ callsign: string; duration: string; ago: string; rxTime?: string; target?: string; gateway?: string }> | null;
  ysfGatewayActivity?: BackendYSFActivity[] | null;
  dmrLastTx?: Array<{ callsign: string; duration: string; ago: string; dmrId?: string; talkgroup?: string }> | null;
  dvSwitchLastTx?: Array<{
    rxTime: string; mode: string; callsign: string; name: string; target: string;
    source: string; duration: string; loss: string; ber: string;
  }> | null;
  ysfConnectedList?: Array<{ callsign: string; ip: string; type: string; since: string; lastActivity?: string }> | null;
  combined24h?: Array<{
    time: string;
    mode: string;
    callsign: string;
    duration: string;
    detail: string;
  }> | null;
  echolinkConnectedList?: EchoLinkStation[] | null;
  echolinkLastHeard?: EchoLinkLastHeard[] | null;
  echolinkUptime?: string | null;
  ysfAvailable?: boolean;
  ysfTrafficAvailable?: boolean;
  dmrAvailable?: boolean;
  echolinkAvailable?: boolean;
  warnings?: string[] | null;
}

export interface SiteProfile {
  id: string;
  name: string;
  visible: boolean;
  url?: string;
  monitoring?: MonitoringOptions | null;
  header?: {
    title: string;
    subtitle: string;
    badge: string;
    dvSwitchTitle?: string;
    nxdnTitle?: string;
    echolinkTitle?: string;
  } | null;
}

@Injectable({
  providedIn: 'root'
})
export class ReflectorService {
  private readonly http = inject(HttpClient);
  private readonly document = inject(DOCUMENT);
  private readonly destroyRef = inject(DestroyRef);

  private readonly statusUrl = this.resolveStatusUrl();
  private readonly selectedProfile = new BehaviorSubject<string>('');
  private readonly refreshRequests = new Subject<void>();

  readonly data = signal<ReflectorDashboardData | null>(null);
  readonly error = signal<string | null>(null);
  readonly loading = signal<boolean>(true);

  /**
   * Resuelve la ruta del endpoint respetando <base href="/ameriboard/">
   * cuando el binario Go embebe el SPA bajo BASE_PATH.
   */
  private resolveStatusUrl(): string {
    const baseHref = this.document.querySelector('base')?.getAttribute('href') ?? '/';
    const normalizedBase = baseHref.endsWith('/') ? baseHref.slice(0, -1) : baseHref;
    return `${normalizedBase}/api/reflector-status`;
  }

  /** Petición única normalizada */
  fetchStatusOnce(profileId = ''): Observable<ReflectorDashboardData | null> {
    const url = profileId ? this.statusUrl.replace('/reflector-status', `/profiles/${encodeURIComponent(profileId)}/status`) : this.statusUrl;
    return this.http.get<BackendStatusRaw>(url).pipe(
      map((raw) => {
        if (!raw?.header || !raw.stats) {
          throw new Error('Respuesta de telemetría incompleta');
        }
        return this.mapBackendToModel(raw);
      }),
      tap((mapped) => {
        this.data.set(mapped);
        this.error.set(null);
        this.loading.set(false);
      }),
      catchError((error: unknown) => {
        this.data.set(null);
        this.error.set(error instanceof HttpErrorResponse && typeof error.error?.message === 'string'
          ? error.error.message : 'Sin conexión con el servidor de telemetría');
        this.loading.set(false);
        return of(null);
      })
    );
  }

  /**
   * Polling reactivo cada N ms (por defecto 5000 ms) que también
   * actualiza los signals internos del servicio.
   */
  pollStatus(periodMs = 5000): Observable<ReflectorDashboardData | null> {
    return this.selectedProfile.pipe(
      switchMap(profileId => merge(interval(periodMs), this.refreshRequests).pipe(
        startWith(0),
        exhaustMap(() => this.fetchStatusOnce(profileId))
      )),
      shareReplay({ bufferSize: 1, refCount: true }),
      takeUntilDestroyed(this.destroyRef)
    );
  }

  refresh(): void {
    this.refreshRequests.next();
  }

  currentProfile(): string {
    return this.selectedProfile.value;
  }

  selectProfile(id: string): void {
    this.data.set(null);
    this.error.set(null);
    this.loading.set(true);
    this.selectedProfile.next(id);
  }

  getProfiles(): Observable<SiteProfile[]> {
    return this.http.get<SiteProfile[]>(this.statusUrl.replace('/reflector-status', '/profiles'));
  }

  private mapBackendToModel(raw: BackendStatusRaw): ReflectorDashboardData {
    const ysfConnected: YsfStation[] = (raw.ysfConnectedList ?? []).map((item) => ({
      callsign: item.callsign.toUpperCase(),
      ip: item.ip,
      gateway: stationType(item.type, item.ip),
      since: item.since,
      lastActivity: item.lastActivity
    }));

    const ysfLastHeard = this.uniqueLastHeard(raw.ysfLastTx ?? []).map(mapYSFActivity);
    const ysfGatewayActivity = (raw.ysfGatewayActivity ?? raw.ysfLastTx ?? []).map(mapYSFActivity);

    const dmrLastHeard: DmrActivity[] = this.uniqueLastHeard(raw.dmrLastTx ?? []).map((tx) => ({
      time: tx.ago,
      callsign: tx.callsign.toUpperCase(),
      dmrId: tx.dmrId || '—',
      talkgroup: tx.talkgroup ? `TG ${tx.talkgroup}` : '—',
      source: '—',
      duration: tx.duration
    }));

    const dvSwitchLastHeard: DVSwitchActivity[] = (raw.dvSwitchLastTx ?? []).map((tx) => ({
      rxTime: tx.rxTime.replace(/^(\d{2})-(\d{2}) (\d{2}:\d{2}:\d{2})$/, '$2/$1 $3'),
      mode: tx.mode,
      callsign: tx.callsign.toUpperCase(),
      name: tx.name || '—',
      target: tx.target || '—',
      source: tx.source || '—',
      duration: tx.duration || '—',
      loss: tx.loss || '—',
      ber: tx.ber || '—'
    }));

    const echolinkConnected: EchoLinkStation[] = (raw.echolinkConnectedList ?? []).map((station) => ({
      number: station.number,
      user: station.user.toUpperCase(),
      attribute: station.attribute,
      node: station.node
    }));
    const echolinkLastHeard: EchoLinkLastHeard[] = (raw.echolinkLastHeard ?? []).map((entry) => ({
      callsign: entry.callsign.toUpperCase(),
      node: entry.node,
      disconnectedAt: entry.disconnectedAt,
      duration: entry.duration
    }));

    return {
      ownReflectors: raw.ownReflectors ?? [],
      ysfAvailable: raw.ysfAvailable !== false,
      ysfTrafficAvailable: raw.ysfTrafficAvailable ?? raw.ysfAvailable !== false,
      ysfReflectorInfo: {
        available: raw.ysfReflectorInfo?.available === true,
        id: raw.ysfReflectorInfo?.id?.trim() || '—',
        name: raw.ysfReflectorInfo?.name?.trim() || '—',
        description: raw.ysfReflectorInfo?.description?.trim() || '',
        port: raw.ysfReflectorInfo?.port?.trim() || '—'
      },
      pysfReflector: {
        available: raw.pysfReflector?.available === true,
        id: raw.pysfReflector?.id?.trim() || '—',
        name: raw.pysfReflector?.name?.trim() || '—',
        description: raw.pysfReflector?.description?.trim() || '',
        port: raw.pysfReflector?.port?.trim() || '—',
        connected: (raw.pysfReflector?.connected ?? []).map(station => ({
          callsign: station.callsign.toUpperCase(),
          ip: station.ip,
          gateway: stationType(station.type, station.ip),
          since: station.since,
          lastActivity: station.lastActivity
        })),
        lastHeard: this.uniqueLastHeard(raw.pysfReflector?.lastHeard ?? []).map(mapYSFActivity),
        gatewayActivity: (raw.pysfReflector?.gatewayActivity ?? raw.pysfReflector?.lastHeard ?? []).map(mapYSFActivity)
      },
      nxdnReflector: {
        available: raw.nxdnReflector?.available === true,
        tg: raw.nxdnReflector?.tg?.trim() || '—',
        port: raw.nxdnReflector?.port?.trim() || '—',
        connected: (raw.nxdnReflector?.connected ?? []).map(station => ({
          callsign: station.callsign.toUpperCase(), ip: station.ip, gateway: stationType(station.type, station.ip),
          since: station.since, lastActivity: station.lastActivity
        })),
        lastHeard: this.uniqueLastHeard(raw.nxdnReflector?.lastHeard ?? []).map(tx => ({
          time: tx.ago, rxTime: tx.rxTime, callsign: tx.callsign.toUpperCase(), target: tx.target || '—',
          gateway: tx.gateway || '—', duration: tx.duration, loss: '—'
        }))
      },
      dmrAvailable: raw.dmrAvailable !== false,
      echolinkAvailable: raw.echolinkAvailable !== false,
      warnings: (raw.warnings ?? []).filter(warning =>
        !((raw.ysfAvailable === false && warning === 'No se encontraron logs YSF recientes') ||
          (raw.dmrAvailable === false && warning === 'No se encontraron logs DMR recientes') ||
          (raw.echolinkAvailable === false && warning === 'EchoLink no está disponible'))),
      header: raw.header,
      stats: {
        ysfConnectedCount: raw.stats.ysfConnectedNow,
        ysfTx24h: raw.stats.ysfTx24h,
        dmrTx24h: raw.stats.dmrTx24h,
        dvSwitchTx24h: raw.stats.dvSwitchTx24h ?? raw.stats.dmrTx24h,
        stations24h: raw.stats.stations24h
      },
      dvSwitchTitle: raw.dvSwitchTitle?.trim() || 'Actividad digital vía DVSwitch',
      nxdnTitle: normalizeNXDNTitle(raw.nxdnTitle),
      echolinkTitle: raw.echolinkTitle?.trim() || DEFAULT_ECHOLINK_TITLE,
      dvSwitchBridges: raw.dvSwitchBridges ?? [],
      ysfConnected,
      ysfLastHeard,
      ysfGatewayActivity,
      dmrLastHeard,
      dvSwitchLastHeard,
      echolinkConnected,
      echolinkLastHeard,
      echolinkUptime: raw.echolinkUptime?.split('\n').filter(line => line.trim() !== '0').join('\n').trim() || '—'
    };
  }

  private uniqueLastHeard<T extends { callsign: string }>(entries: T[]): T[] {
    const seen = new Set<string>();
    return entries.filter((entry) => {
      const callsign = entry.callsign.trim().toUpperCase();
      if (!callsign || seen.has(callsign)) {
        return false;
      }
      seen.add(callsign);
      return true;
    });
  }
}
