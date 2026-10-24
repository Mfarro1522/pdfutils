export namespace app {
	
	export class ToolInfo {
	    id: string;
	    available: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ToolInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.available = source["available"];
	    }
	}

}

export namespace tools {
	
	export class Request {
	    Inputs: string[];
	    Options: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new Request(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Inputs = source["Inputs"];
	        this.Options = source["Options"];
	    }
	}
	export class Result {
	    Outputs: string[];
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Outputs = source["Outputs"];
	    }
	}

}

