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
	export class ExplorerItem {
	    name: string;
	    system: boolean;
	    inactive: boolean;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new ExplorerItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.system = source["system"];
	        this.inactive = source["inactive"];
	        this.detail = source["detail"];
	    }
	}
	export class ExplorerGroup {
	    kind: string;
	    title: string;
	    items: ExplorerItem[];
	
	    static createFrom(source: any = {}) {
	        return new ExplorerGroup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.title = source["title"];
	        this.items = this.convertValues(source["items"], ExplorerItem);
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
	export class Explorer {
	    groups: ExplorerGroup[];
	
	    static createFrom(source: any = {}) {
	        return new Explorer(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.groups = this.convertValues(source["groups"], ExplorerGroup);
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
	
	
	export class FieldRow {
	    position: number;
	    name: string;
	    type: string;
	    domain: string;
	    notNull: boolean;
	    default: string;
	    computed: string;
	    identity: string;
	    collation: string;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new FieldRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.position = source["position"];
	        this.name = source["name"];
	        this.type = source["type"];
	        this.domain = source["domain"];
	        this.notNull = source["notNull"];
	        this.default = source["default"];
	        this.computed = source["computed"];
	        this.identity = source["identity"];
	        this.collation = source["collation"];
	        this.description = source["description"];
	    }
	}
	export class IndexRow {
	    name: string;
	    unique: boolean;
	    descending: boolean;
	    active: boolean;
	    fields: string;
	    condition: string;
	    constraint: string;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new IndexRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.unique = source["unique"];
	        this.descending = source["descending"];
	        this.active = source["active"];
	        this.fields = source["fields"];
	        this.condition = source["condition"];
	        this.constraint = source["constraint"];
	        this.description = source["description"];
	    }
	}
	export class KeyRow {
	    name: string;
	    kind: string;
	    fields: string;
	    ref: string;
	    onUpdate: string;
	    onDelete: string;
	    check: string;
	    index: string;
	
	    static createFrom(source: any = {}) {
	        return new KeyRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.kind = source["kind"];
	        this.fields = source["fields"];
	        this.ref = source["ref"];
	        this.onUpdate = source["onUpdate"];
	        this.onDelete = source["onDelete"];
	        this.check = source["check"];
	        this.index = source["index"];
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
	export class TriggerRow {
	    name: string;
	    type: string;
	    position: number;
	    active: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TriggerRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.type = source["type"];
	        this.position = source["position"];
	        this.active = source["active"];
	    }
	}
	export class RelationDetails {
	    kind: string;
	    name: string;
	    description: string;
	    fields: FieldRow[];
	    keys: KeyRow[];
	    indices: IndexRow[];
	    triggers: TriggerRow[];
	
	    static createFrom(source: any = {}) {
	        return new RelationDetails(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.fields = this.convertValues(source["fields"], FieldRow);
	        this.keys = this.convertValues(source["keys"], KeyRow);
	        this.indices = this.convertValues(source["indices"], IndexRow);
	        this.triggers = this.convertValues(source["triggers"], TriggerRow);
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

