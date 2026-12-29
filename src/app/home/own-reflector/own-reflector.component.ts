import { HttpClient, HttpErrorResponse, HttpHeaders } from '@angular/common/http';
import { DatePipe, DOCUMENT } from '@angular/common';
import { Component, computed, effect, ElementRef, inject, input, output, signal, untracked, viewChild } from '@angular/core';
import { OwnReflector, OwnReflectorStation } from '../../core/models/reflector.model';
import { ListenLiveComponent } from '../../shared/listen-live/listen-live.component';
import { TablePagination, TablePaginationComponent } from '../../shared/table-pagination/table-pagination.component';

interface ModerationLists {
  muted: string[];
  banned: string[];
  kicked: { callsign: string; ip: string; until: string }[];
}

interface ModerationRequest {
  action: 'rules' | 'mute' | 'unmute' | 'ban' | 'unban' | 'disconnect' | 'allow';
  callsign?: string;
  ip?: string;
  address?: string;
  minutes?: number;
}

interface PendingAction {
  kind: 'ban' | 'disconnect';
  callsign: string;
  ip?: string;
  address?: string;
}

/** Tarjeta de una instancia del reflector YSF propio, con su moderación. */
@Component({
  selector: 'app-own-reflector',
  imports: [DatePipe, ListenLiveComponent, TablePaginationComponent],
  templateUrl: './own-reflector.component.html',
  styleUrls: ['../reflector-dashboard/reflector-dashboard.components.scss', './own-reflector.component.scss']
})
export class OwnReflectorComponent {
  private readonly http = inject(HttpClient);
  private readonly document = inject(DOCUMENT);

  readonly reflector = input.required<OwnReflector>();
  readonly isAdmin = input(false);
  readonly profileId = input('');
  readonly changed = output<void>();

  readonly lists = signal<ModerationLists>({ muted: [], banned: [], kicked: [] });
  readonly busy = signal(false);
  readonly error = signal('');
  readonly pending = signal<PendingAction | null>(null);
  private readonly dialog = viewChild<ElementRef<HTMLDialogElement>>('confirmDialog');

  readonly connectedPages = new TablePagination(
    computed(() => this.reflector().connected),
    station => [station.callsign, station.lastCallsign ?? '', station.ip]
  );
  readonly heardPages = new TablePagination(
    computed(() => this.reflector().lastHeard),
    item => [item.callsign, item.gateway, item.via ?? '', item.time]
  );

  private readonly moderationKey = computed(() => (this.isAdmin() ? `${this.profileId()}|${this.reflector().id}` : ''));

  constructor() {
    effect(() => {
      if (this.moderationKey()) untracked(() => this.moderate({ action: 'rules' }));
    });
  }

  moderate(request: ModerationRequest): void {
    const base = new URL('.', this.document.baseURI).pathname.replace(/\/$/, '');
    const profile = this.profileId() ? `profiles/${encodeURIComponent(this.profileId())}/` : 'admin/';
    const url = `${base}/api/${profile}reflectors/${encodeURIComponent(this.reflector().id)}/action`;
    const reading = request.action === 'rules';
    if (!reading) this.busy.set(true);
    this.error.set('');
    this.http.post<ModerationLists>(url, request, {
      headers: new HttpHeaders({ 'X-Ameriboard-Request': '1' })
    }).subscribe({
      next: view => {
        this.lists.set({ muted: view.muted ?? [], banned: view.banned ?? [], kicked: view.kicked ?? [] });
        if (!reading) {
          this.busy.set(false);
          this.changed.emit();
        }
      },
      error: (response: HttpErrorResponse) => {
        this.busy.set(false);
        this.error.set(response.error?.message || 'No fue posible completar la acción de moderación.');
      }
    });
  }

  toggleMute(callsign: string, muted: boolean): void {
    this.moderate({ action: muted ? 'unmute' : 'mute', callsign });
  }

  askDisconnect(station: OwnReflectorStation): void {
    this.open({ kind: 'disconnect', callsign: station.callsign, address: station.address });
  }

  askBan(callsign: string, ip?: string): void {
    this.open({ kind: 'ban', callsign, ip });
  }

  confirm(event: Event): void {
    event.preventDefault();
    const pending = this.pending();
    if (!pending) return;
    const form = new FormData(event.target as HTMLFormElement);
    if (pending.kind === 'disconnect') {
      const minutes = Math.max(0, Math.min(1440, Math.trunc(Number(form.get('minutes')) || 0)));
      this.moderate({ action: 'disconnect', address: pending.address, minutes });
    } else {
      this.moderate({ action: 'ban', callsign: pending.callsign, ...(form.has('includeIp') && pending.ip ? { ip: pending.ip } : {}) });
    }
    this.closeDialog();
  }

  closeDialog(): void {
    this.dialog()?.nativeElement.close();
    this.pending.set(null);
  }

  unban(value: string): void {
    // El servidor mezcla indicativos e IPs en la misma lista.
    const isIp = value.includes('.') || value.includes(':');
    this.moderate(isIp ? { action: 'unban', ip: value } : { action: 'unban', callsign: value });
  }

  private open(action: PendingAction): void {
    this.pending.set(action);
    this.dialog()?.nativeElement.showModal();
  }
}
