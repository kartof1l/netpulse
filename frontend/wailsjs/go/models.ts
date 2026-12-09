export namespace main {
	
	export class Stage {
	    ok: boolean;
	    kind: string;
	    ms: number;
	    detail?: string;
	
	    static createFrom(source: any = {}) {
	        return new Stage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.kind = source["kind"];
	        this.ms = source["ms"];
	        this.detail = source["detail"];
	    }
	}
	export class Chain {
	    gateway: Stage;
	    isp: Stage;
	
	    static createFrom(source: any = {}) {
	        return new Chain(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.gateway = this.convertValues(source["gateway"], Stage);
	        this.isp = this.convertValues(source["isp"], Stage);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Pos {
	    x: number;
	    y: number;
	
	    static createFrom(source: any = {}) {
	        return new Pos(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.x = source["x"];
	        this.y = source["y"];
	    }
	}
	export class NodeGamma {
	    a: string;
	    b: string;
	    c: string;
	
	    static createFrom(source: any = {}) {
	        return new NodeGamma(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.a = source["a"];
	        this.b = source["b"];
	        this.c = source["c"];
	    }
	}
	export class SavedView {
	    name: string;
	    payload: string;
	
	    static createFrom(source: any = {}) {
	        return new SavedView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.payload = source["payload"];
	    }
	}
	export class Target {
	    id: string;
	    name: string;
	    host: string;
	    x: number;
	    y: number;
	    builtin: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Target(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.host = source["host"];
	        this.x = source["x"];
	        this.y = source["y"];
	        this.builtin = source["builtin"];
	    }
	}
	export class Config {
	    targets: Target[];
	    views: SavedView[];
	    nodes: Record<string, NodeGamma>;
	    chain: Record<string, Pos>;
	    zapret_path: string;
	    zapret_auto: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.targets = this.convertValues(source["targets"], Target);
	        this.views = this.convertValues(source["views"], SavedView);
	        this.nodes = this.convertValues(source["nodes"], NodeGamma, true);
	        this.chain = this.convertValues(source["chain"], Pos, true);
	        this.zapret_path = source["zapret_path"];
	        this.zapret_auto = source["zapret_auto"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Metrics {
	    rtt: number;
	    kbps: number;
	    loss: number;
	    rate: number;
	    lat: number;
	    stab: number;
	    score: number;
	    level: string;
	    up: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Metrics(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rtt = source["rtt"];
	        this.kbps = source["kbps"];
	        this.loss = source["loss"];
	        this.rate = source["rate"];
	        this.lat = source["lat"];
	        this.stab = source["stab"];
	        this.score = source["score"];
	        this.level = source["level"];
	        this.up = source["up"];
	    }
	}
	
	
	
	
	export class VPNInfo {
	    active: boolean;
	    via: boolean;
	
	    static createFrom(source: any = {}) {
	        return new VPNInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.via = source["via"];
	    }
	}
	export class Verdict {
	    level: string;
	    who: string;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new Verdict(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.level = source["level"];
	        this.who = source["who"];
	        this.text = source["text"];
	    }
	}
	export class TargetProbe {
	    dns: Stage;
	    tcp: Stage;
	    tls: Stage;
	    http: Stage;
	
	    static createFrom(source: any = {}) {
	        return new TargetProbe(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dns = this.convertValues(source["dns"], Stage);
	        this.tcp = this.convertValues(source["tcp"], Stage);
	        this.tls = this.convertValues(source["tls"], Stage);
	        this.http = this.convertValues(source["http"], Stage);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TargetState {
	    id: string;
	    name: string;
	    host: string;
	    x: number;
	    y: number;
	    builtin: boolean;
	    probe: TargetProbe;
	    verdict: Verdict;
	    history: number[];
	    metrics: Metrics;
	
	    static createFrom(source: any = {}) {
	        return new TargetState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.host = source["host"];
	        this.x = source["x"];
	        this.y = source["y"];
	        this.builtin = source["builtin"];
	        this.probe = this.convertValues(source["probe"], TargetProbe);
	        this.verdict = this.convertValues(source["verdict"], Verdict);
	        this.history = source["history"];
	        this.metrics = this.convertValues(source["metrics"], Metrics);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class State {
	    ts: number;
	    up: boolean;
	    chain: Chain;
	    targets: TargetState[];
	    global: Verdict;
	    max_kbps: number;
	    max_kbps_at: number;
	    vpn: VPNInfo;
	
	    static createFrom(source: any = {}) {
	        return new State(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ts = source["ts"];
	        this.up = source["up"];
	        this.chain = this.convertValues(source["chain"], Chain);
	        this.targets = this.convertValues(source["targets"], TargetState);
	        this.global = this.convertValues(source["global"], Verdict);
	        this.max_kbps = source["max_kbps"];
	        this.max_kbps_at = source["max_kbps_at"];
	        this.vpn = this.convertValues(source["vpn"], VPNInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	
	
	export class ZapretState {
	    path: string;
	    auto: boolean;
	    running: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ZapretState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.auto = source["auto"];
	        this.running = source["running"];
	    }
	}

}

