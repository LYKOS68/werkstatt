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
	export class Info {
	    app_name: string;
	    session_id: string;
	    data_path: string;
	    online: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Info(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.app_name = source["app_name"];
	        this.session_id = source["session_id"];
	        this.data_path = source["data_path"];
	        this.online = source["online"];
	    }
	}
	export class SignalResult {
	    correlation_id: string;
	    accepted: boolean;
	    word_count: number;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new SignalResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.correlation_id = source["correlation_id"];
	        this.accepted = source["accepted"];
	        this.word_count = source["word_count"];
	        this.message = source["message"];
	    }
	}
	export class Usage {
	    app_starts: number;
	    signals_ok: number;
	    signal_errors: number;
	
	    static createFrom(source: any = {}) {
	        return new Usage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.app_starts = source["app_starts"];
	        this.signals_ok = source["signals_ok"];
	        this.signal_errors = source["signal_errors"];
	    }
	}

}

