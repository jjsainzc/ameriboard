import { DOCUMENT } from '@angular/common';
import { HttpClient, HttpErrorResponse, HttpHeaders } from '@angular/common/http';
import { Component, computed, effect, ElementRef, inject, input, output, signal, untracked, viewChild } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';

export interface ReflectorInstance {
  id: string;
  name: string;
  description: string;
  number: number;
  port: number;
  enabled: boolean;
  bridgeGroup: string;
  txTimeout: number;
  checkCallsign: boolean;
  running: boolean;
  error?: string;
}

export interface EchoLinkBridge {
  reflectorId: string;
  available: boolean;
  running: boolean;
  error?: string;
}

/** Alta, baja y configuración de las instancias del reflector YSF propio. */
@Component({
  selector: 'app-reflector-admin',
  imports: [ReactiveFormsModule],
  templateUrl: './reflector-admin.component.html',
  styleUrl: './reflector-admin.component.scss'
})
export class ReflectorAdminComponent {
  private readonly http = inject(HttpClient);
  private readonly fb = inject(FormBuilder).nonNullable;
  private readonly document = inject(DOCUMENT);
  private readonly base = (this.document.querySelector('base')?.getAttribute('href') ?? '/').replace(/\/$/, '');
  private readonly url = `${this.base}/api/admin/reflectors`;
  private readonly bridgeUrl = `${this.base}/api/admin/echolink-bridge`;
  private readonly options = { headers: new HttpHeaders({ 'X-Ameriboard-Request': '1' }) };
  private readonly formDialog = viewChild<ElementRef<HTMLDialogElement>>('formDialog');

  readonly profileId = input('');
  readonly changed = output<void>();
  readonly instances = signal<ReflectorInstance[]>([]);
  readonly loading = signal(true);
  readonly loadFailed = signal(false);
  readonly echoBridge = signal<EchoLinkBridge | null>(null);
  readonly bridgeGroups = computed(() => [...new Set(this.instances().map(item => item.bridgeGroup).filter(Boolean))]);
  /** null: formulario cerrado; '': instancia nueva. */
  readonly editing = signal<string | null>(null);
  readonly deleting = signal<string | null>(null);
  readonly busy = signal(false);
  readonly error = signal('');

  readonly form = this.fb.group({
    name: ['', [Validators.required, Validators.maxLength(16), Validators.pattern(/^[ -~]*\S[ -~]*$/)]],
    description: ['', [Validators.maxLength(14), Validators.pattern(/^[ -~]*$/)]],
    number: [0, [Validators.required, Validators.min(0), Validators.max(99999)]],
    port: [42002, [Validators.required, Validators.min(1024), Validators.max(65535)]],
    enabled: [true],
    bridgeGroup: ['', [Validators.maxLength(24), Validators.pattern(/^[A-Za-z0-9 _-]*$/)]],
    txTimeout: [180, [Validators.required, Validators.min(0), Validators.max(3600)]],
    checkCallsign: [true]
  });

  constructor() {
    effect(() => {
      const profileId = this.profileId();
      untracked(() => {
        this.loading.set(true);
        this.loadFailed.set(false);
        this.instances.set([]);
        this.deleting.set(null);
        if (this.editing() !== null) this.closeForm();
        this.load(profileId);
      });
    });
  }

  load(profileId = this.profileId()): void {
    const url = this.reflectorUrl(profileId);
    this.loading.set(true);
    this.loadFailed.set(false);
    this.error.set('');
    this.http.get<ReflectorInstance[]>(url, this.options).subscribe({
      next: instances => {
        if (this.profileId() === profileId) {
          this.instances.set(instances ?? []);
          this.loading.set(false);
        }
      },
      error: (response: HttpErrorResponse) => {
        if (this.profileId() === profileId) {
          this.loading.set(false);
          this.loadFailed.set(true);
          this.fail(response, 'No se pudieron cargar los reflectores.');
        }
      }
    });
    if (profileId) {
      this.echoBridge.set(null);
    } else {
      this.loadBridge();
    }
  }

  loadBridge(): void {
    if (this.profileId()) return;
    this.http.get<EchoLinkBridge>(this.bridgeUrl).subscribe({
      next: bridge => {
        if (!this.profileId()) this.echoBridge.set(bridge);
      },
      // Sin reflector propio no hay puente que ofrecer.
      error: () => {
        if (!this.profileId()) this.echoBridge.set(null);
      }
    });
  }

  setBridge(reflectorId: string): void {
    if (this.busy() || this.profileId()) return;
    this.busy.set(true);
    this.error.set('');
    this.http.put<EchoLinkBridge>(this.bridgeUrl, { reflectorId }, this.options).subscribe({
      next: bridge => {
        this.busy.set(false);
        this.echoBridge.set(bridge);
        // El arranque de DVSwitch tarda unos segundos.
        setTimeout(() => this.loadBridge(), 4000);
      },
      error: (response: HttpErrorResponse) => this.fail(response, 'No se pudo cambiar el puente EchoLink.')
    });
  }

  add(): void {
    const used = new Set(this.instances().map(item => item.port));
    let port = 42002;
    while (used.has(port)) port++;
    this.form.reset({ port });
    this.open('');
  }

  edit(instance: ReflectorInstance): void {
    const { id, running, error, ...config } = instance;
    this.form.reset(config);
    this.open(id);
  }

  save(): void {
    const id = this.editing();
    if (id === null || this.busy() || this.form.invalid) return;
    this.busy.set(true);
    this.error.set('');
    const body = this.form.getRawValue();
    const profileId = this.profileId();
    const url = this.reflectorUrl(profileId);
    const request = id
      ? this.http.put(`${url}/${encodeURIComponent(id)}`, { id, ...body }, this.options)
      : this.http.post(url, body, this.options);
    request.subscribe({
      next: () => {
        this.busy.set(false);
        this.closeForm();
        if (this.profileId() === profileId) this.load(profileId);
        this.changed.emit();
      },
      error: (response: HttpErrorResponse) => this.fail(response, 'No se pudo guardar el reflector.')
    });
  }

  remove(id: string): void {
    this.busy.set(true);
    this.error.set('');
    const profileId = this.profileId();
    const url = this.reflectorUrl(profileId);
    this.http.delete(`${url}/${encodeURIComponent(id)}`, this.options).subscribe({
      next: () => {
        this.busy.set(false);
        this.deleting.set(null);
        if (this.profileId() === profileId) this.load(profileId);
        this.changed.emit();
      },
      error: (response: HttpErrorResponse) => this.fail(response, 'No se pudo eliminar el reflector.')
    });
  }

  closeForm(): void {
    this.formDialog()?.nativeElement.close();
    this.editing.set(null);
    this.error.set('');
  }

  cancelDialog(event: Event): void {
    event.preventDefault();
    if (!this.busy()) this.closeForm();
  }

  private open(id: string): void {
    this.error.set('');
    this.deleting.set(null);
    this.editing.set(id);
    this.formDialog()?.nativeElement.showModal();
  }

  private fail(response: HttpErrorResponse, message: string): void {
    this.busy.set(false);
    this.error.set(response.error?.message || message);
  }

  private reflectorUrl(profileId: string): string {
    return profileId
      ? `${this.base}/api/profiles/${encodeURIComponent(profileId)}/reflectors`
      : this.url;
  }
}
