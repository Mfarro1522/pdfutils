export namespace app {
	
	export class ToolInfo {
	    id: string;
	    available: boolean;
	    missing?: string;
	
	    static createFrom(source: any = {}) {
	        return new ToolInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.available = source["available"];
	        this.missing = source["missing"];
	    }
	}

}

export namespace ext {
	
	export class Availability {
	    ghostscript: boolean;
	    libreOffice: boolean;
	    tesseract: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Availability(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ghostscript = source["ghostscript"];
	        this.libreOffice = source["libreOffice"];
	        this.tesseract = source["tesseract"];
	    }
	}

}

export namespace frontend {
	
	export class FileFilter {
	    DisplayName: string;
	    Pattern: string;
	
	    static createFrom(source: any = {}) {
	        return new FileFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.DisplayName = source["DisplayName"];
	        this.Pattern = source["Pattern"];
	    }
	}

}

export namespace tools {
	
	export class Request {
	    Inputs: string[];
	    Suffix: string;
	    Options: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new Request(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Inputs = source["Inputs"];
	        this.Suffix = source["Suffix"];
	        this.Options = source["Options"];
	    }
	}
	export class Result {
	    Outputs: string[];
	    Info: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Outputs = source["Outputs"];
	        this.Info = source["Info"];
	    }
	}

}

