export namespace browser {
	
	export class CapturedAPI {
	    url: string;
	    method: string;
	    headers: Record<string, string>;
	    body: string;
	
	    static createFrom(source: any = {}) {
	        return new CapturedAPI(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.method = source["method"];
	        this.headers = source["headers"];
	        this.body = source["body"];
	    }
	}
	export class WSFrame {
	    url: string;
	    direction: string;
	    opcode: number;
	    data: string;
	    time: string;
	
	    static createFrom(source: any = {}) {
	        return new WSFrame(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.direction = source["direction"];
	        this.opcode = source["opcode"];
	        this.data = source["data"];
	        this.time = source["time"];
	    }
	}

}

export namespace database {
	
	export class DashboardStats {
	    total: number;
	    completed: number;
	    failed: number;
	    running: number;
	
	    static createFrom(source: any = {}) {
	        return new DashboardStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.completed = source["completed"];
	        this.failed = source["failed"];
	        this.running = source["running"];
	    }
	}
	export class LogEntry {
	    id: number;
	    task_id?: number;
	    level: string;
	    message: string;
	    created_at: string;
	
	    static createFrom(source: any = {}) {
	        return new LogEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.task_id = source["task_id"];
	        this.level = source["level"];
	        this.message = source["message"];
	        this.created_at = source["created_at"];
	    }
	}
	export class Output {
	    id: number;
	    task_id: number;
	    file_path: string;
	    file_type: string;
	    thumbnail_path?: string;
	    created_at: string;
	
	    static createFrom(source: any = {}) {
	        return new Output(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.task_id = source["task_id"];
	        this.file_path = source["file_path"];
	        this.file_type = source["file_type"];
	        this.thumbnail_path = source["thumbnail_path"];
	        this.created_at = source["created_at"];
	    }
	}
	export class Project {
	    id: number;
	    name: string;
	    type: string;
	    config_json: string;
	    created_at: string;
	
	    static createFrom(source: any = {}) {
	        return new Project(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.type = source["type"];
	        this.config_json = source["config_json"];
	        this.created_at = source["created_at"];
	    }
	}
	export class Task {
	    id: number;
	    project_id: number;
	    type: string;
	    prompt: string;
	    status: string;
	    model: string;
	    config_json: string;
	    retry_count: number;
	    created_at: string;
	    updated_at: string;
	    outputs?: Output[];
	
	    static createFrom(source: any = {}) {
	        return new Task(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.project_id = source["project_id"];
	        this.type = source["type"];
	        this.prompt = source["prompt"];
	        this.status = source["status"];
	        this.model = source["model"];
	        this.config_json = source["config_json"];
	        this.retry_count = source["retry_count"];
	        this.created_at = source["created_at"];
	        this.updated_at = source["updated_at"];
	        this.outputs = this.convertValues(source["outputs"], Output);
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

export namespace main {
	
	export class TaskInput {
	    type: string;
	    prompt: string;
	    model: string;
	    configJson: string;
	
	    static createFrom(source: any = {}) {
	        return new TaskInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.prompt = source["prompt"];
	        this.model = source["model"];
	        this.configJson = source["configJson"];
	    }
	}

}

