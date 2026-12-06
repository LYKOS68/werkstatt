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
	    message?: string;
	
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
	    title: string;
	    status: string;
	    evidence: string;
	    updated_at: string;
	
	    static createFrom(source: any = {}) {
	        return new Goal(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.status = source["status"];
	        this.evidence = source["evidence"];
	        this.updated_at = source["updated_at"];
	    }
	}
	export class Metrics {
	    starts: number;
	    successful_signals: number;
	    failed_signals: number;
	    uptime_seconds: number;
	    error_operations: number;
	
	    static createFrom(source: any = {}) {
	        return new Metrics(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.starts = source["starts"];
	        this.successful_signals = source["successful_signals"];
	        this.failed_signals = source["failed_signals"];
	        this.uptime_seconds = source["uptime_seconds"];
	        this.error_operations = source["error_operations"];
	    }
	}
	export class Snapshot {
	    system_name: string;
	    core_name: string;
	    theme: string;
	    data_path: string;
	    session_id: string;
	    schema_version: string;
	    events: Event[];
	    goals: Goal[];
	    metrics: Metrics;
	    placeholders: string[];
	
	    static createFrom(source: any = {}) {
	        return new Snapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.system_name = source["system_name"];
	        this.core_name = source["core_name"];
	        this.theme = source["theme"];
	        this.data_path = source["data_path"];
	        this.session_id = source["session_id"];
	        this.schema_version = source["schema_version"];
	        this.events = this.convertValues(source["events"], Event);
	        this.goals = this.convertValues(source["goals"], Goal);
	        this.metrics = this.convertValues(source["metrics"], Metrics);
	        this.placeholders = source["placeholders"];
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

