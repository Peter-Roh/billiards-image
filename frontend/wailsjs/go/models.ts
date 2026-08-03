export namespace project {
	
	export class Arrow {
	    from: number[];
	    to: number[];
	    color?: string;
	    style?: string;
	
	    static createFrom(source: any = {}) {
	        return new Arrow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.to = source["to"];
	        this.color = source["color"];
	        this.style = source["style"];
	    }
	}
	export class Ball {
	    id: string;
	    x: number;
	    y: number;
	    color: string;
	    label: string;
	    radius?: number;
	    stroke?: string;
	
	    static createFrom(source: any = {}) {
	        return new Ball(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.x = source["x"];
	        this.y = source["y"];
	        this.color = source["color"];
	        this.label = source["label"];
	        this.radius = source["radius"];
	        this.stroke = source["stroke"];
	    }
	}
	export class Table {
	    width: number;
	    height: number;
	    cushion: number;
	
	    static createFrom(source: any = {}) {
	        return new Table(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.width = source["width"];
	        this.height = source["height"];
	        this.cushion = source["cushion"];
	    }
	}
	export class Diagram {
	    title: string;
	    table: Table;
	    balls: Ball[];
	    arrows: Arrow[];
	
	    static createFrom(source: any = {}) {
	        return new Diagram(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.table = this.convertValues(source["table"], Table);
	        this.balls = this.convertValues(source["balls"], Ball);
	        this.arrows = this.convertValues(source["arrows"], Arrow);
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

