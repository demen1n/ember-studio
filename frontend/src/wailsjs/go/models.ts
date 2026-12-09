export namespace api {
	
	export class ServerInfo {
	    version: string;
	    ods: string;
	    charset: string;
	
	    static createFrom(source: any = {}) {
	        return new ServerInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.ods = source["ods"];
	        this.charset = source["charset"];
	    }
	}
	export class Connection {
	    id: string;
	    profileId: string;
	    name: string;
	    env: string;
	    readOnly: boolean;
	    server: ServerInfo;
	
	    static createFrom(source: any = {}) {
	        return new Connection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.profileId = source["profileId"];
	        this.name = source["name"];
	        this.env = source["env"];
	        this.readOnly = source["readOnly"];
	        this.server = this.convertValues(source["server"], ServerInfo);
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
	export class Profile {
	    id: string;
	    name: string;
	    host: string;
	    port: number;
	    database: string;
	    user: string;
	    role: string;
	    charset: string;
	    env: string;
	    readOnly: boolean;
	    hasPassword: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Profile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.database = source["database"];
	        this.user = source["user"];
	        this.role = source["role"];
	        this.charset = source["charset"];
	        this.env = source["env"];
	        this.readOnly = source["readOnly"];
	        this.hasPassword = source["hasPassword"];
	    }
	}
	export class ProfileInput {
	    id: string;
	    name: string;
	    host: string;
	    port: number;
	    database: string;
	    user: string;
	    role: string;
	    charset: string;
	    env: string;
	    readOnly: boolean;
	    hasPassword: boolean;
	    password: string;
	
	    static createFrom(source: any = {}) {
	        return new ProfileInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.database = source["database"];
	        this.user = source["user"];
	        this.role = source["role"];
	        this.charset = source["charset"];
	        this.env = source["env"];
	        this.readOnly = source["readOnly"];
	        this.hasPassword = source["hasPassword"];
	        this.password = source["password"];
	    }
	}

}

