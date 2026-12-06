export namespace main {
	
	export class Event {
	    id: string;
	    timestamp: string;
	    session_id: string;
	    correlation_id: string;
	    source: string;
	    event_type: string;
	    status: string;
	    duration_ms?: number;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new Event(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.timestamp = source["timestamp"];
	        this.session_id = source["session_id"];
	        this.correlation_id = source["correlation_id"];
	        this.source = source["source"];
	        this.event_type = source["event_type"];
	        this.status = source["status"];
	        this.duration_ms = source["duration_ms"];
	        this.message = source["message"];
	    }
	}
	export class Goal {
	    id: string;
	    name: string;
	    status: string;
	    evidence: string;
	    timestamp: string;
	
	    static createFrom(source: any = {}) {
	        return new Goal(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.status = source["status"];
	        this.evidence = source["evidence"];
	        this.timestamp = source["timestamp"];
	    }
	}
	export class SignalResult {
	    words: number;
	    status: string;
	    correlation_id: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new SignalResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.words = source["words"];
	        this.status = source["status"];
	        this.correlation_id = source["correlation_id"];
	        this.message = source["message"];
	    }
	}
	export class State {
	    system_id: string;
	    session_id: string;
	    data_path: string;
	    theme: string;
	    schema: number;
	    starts: number;
	    success: number;
	    failures: number;
	    uptime: number;
	    events: Event[];
	    goals: Goal[];
	    history: Goal[];
	
	    static createFrom(source: any = {}) {
	        return new State(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.system_id = source["system_id"];
	        this.session_id = source["session_id"];
	        this.data_path = source["data_path"];
	        this.theme = source["theme"];
	        this.schema = source["schema"];
	        this.starts = source["starts"];
	        this.success = source["success"];
	        this.failures = source["failures"];
	        this.uptime = source["uptime"];
	        this.events = this.convertValues(source["events"], Event);
	        this.goals = this.convertValues(source["goals"], Goal);
	        this.history = this.convertValues(source["history"], Goal);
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

}

