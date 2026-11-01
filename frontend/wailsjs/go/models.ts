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

export namespace pdfoffice {
	
	export class Image {
	    x: number;
	    y: number;
	    width: number;
	    height: number;
	    data?: number[];
	
	    static createFrom(source: any = {}) {
	        return new Image(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.x = source["x"];
	        this.y = source["y"];
	        this.width = source["width"];
	        this.height = source["height"];
	        this.data = source["data"];
	    }
	}
	export class Run {
	    text: string;
	    x: number;
	    y: number;
	    width: number;
	    size: number;
	    angle?: number;
	    font?: string;
	    generic?: string;
	    bold?: boolean;
	    italic?: boolean;
	    color?: string;
	    hidden?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Run(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.x = source["x"];
	        this.y = source["y"];
	        this.width = source["width"];
	        this.size = source["size"];
	        this.angle = source["angle"];
	        this.font = source["font"];
	        this.generic = source["generic"];
	        this.bold = source["bold"];
	        this.italic = source["italic"];
	        this.color = source["color"];
	        this.hidden = source["hidden"];
	    }
	}
	export class Page {
	    width: number;
	    height: number;
	    runs: Run[];
	    images: Image[];
	    background?: number[];
	    backgroundColor?: string;
	
	    static createFrom(source: any = {}) {
	        return new Page(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.width = source["width"];
	        this.height = source["height"];
	        this.runs = this.convertValues(source["runs"], Run);
	        this.images = this.convertValues(source["images"], Image);
	        this.background = source["background"];
	        this.backgroundColor = source["backgroundColor"];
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

