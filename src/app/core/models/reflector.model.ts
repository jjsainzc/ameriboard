export interface YsfStation {
  callsign: string;
  ip: string;
  gateway: string;
  since: string;
  lastActivity?: string;
  lastCallsign?: string;
}

export interface YsfActivity {
  time: string;
  rxTime?: string;
  callsign: string;
  target: string;
  gateway: string;
  duration: string;
  loss: string;
}

export interface DmrActivity {
  time: string;
  callsign: string;
  dmrId: string;
  talkgroup: string;
  source: string;
  duration: string;
}

export interface DVSwitchActivity {
  rxTime: string;
  mode: string;
  callsign: string;
  name: string;
  target: string;
  source: string;
  duration: string;
  loss: string;
  ber: string;
}

export interface EchoLinkStation {
  number: string;
  user: string;
  attribute: string;
  node?: string;
}

export interface EchoLinkLastHeard {
  callsign: string;
  node?: string;
  disconnectedAt: string;
  duration: string;
}

export interface DVSwitchBridge {
  modeA: string;
  modeB: string;
}

export interface YsfReflectorInfo {
  available: boolean;
  id: string;
  name: string;
  description: string;
  port: string;
}

export interface PysfReflectorData {
  available: boolean;
  id: string;
  name: string;
  description: string;
  port: string;
  connected: YsfStation[];
  lastHeard: YsfActivity[];
  gatewayActivity?: YsfActivity[];
}

export interface OwnReflectorStation {
  callsign: string;
  ip: string;
  address: string;
  since: string;
  lastActivity?: string;
  lastCallsign?: string;
  type?: string;
  muted: boolean;
}

export interface OwnReflectorActivity {
  time: string;
  callsign: string;
  gateway: string;
  duration: string;
  via?: string;
  ago?: string;
  target?: string;
  loss?: string;
  muted: boolean;
}

/** Instancia del reflector YSF propio de Ameriboard. */
export interface OwnReflector {
  id: string;
  name: string;
  description: string;
  number: string;
  port: number;
  bridgeGroup?: string;
  running: boolean;
  transmitting?: string;
  connected: OwnReflectorStation[];
  lastHeard: OwnReflectorActivity[];
}

export interface ReflectorDashboardData {
  ownReflectors?: OwnReflector[];
  ysfAvailable: boolean;
  ysfTrafficAvailable: boolean;
  ysfReflectorInfo: YsfReflectorInfo;
  pysfReflector: PysfReflectorData;
  nxdnReflector: {
    available: boolean;
    tg: string;
    port: string;
    connected: YsfStation[];
    lastHeard: YsfActivity[];
  };
  dmrAvailable: boolean;
  echolinkAvailable: boolean;
  warnings: string[];
  header: {
    title: string;
    subtitle: string;
    badge: string;
    localBridgeStatus: string;
    lastUpdate: string;
  };
  dvSwitchTitle: string;
  nxdnTitle: string;
  echolinkTitle: string;
  dvSwitchBridges: DVSwitchBridge[];
  stats: {
    ysfConnectedCount: number;
    ysfTx24h: number;
    dmrTx24h: number;
    dvSwitchTx24h: number;
    stations24h: number;
  };
  ysfConnected: YsfStation[];
  ysfLastHeard: YsfActivity[];
  ysfGatewayActivity?: YsfActivity[];
  dmrLastHeard: DmrActivity[];
  dvSwitchLastHeard: DVSwitchActivity[];
  echolinkConnected: EchoLinkStation[];
  echolinkLastHeard: EchoLinkLastHeard[];
  echolinkUptime: string;
}
