export namespace api {
	
	export class About {
	    version: string;
	    system: diag.System;
	
	    static createFrom(source: any = {}) {
	        return new About(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.system = this.convertValues(source["system"], diag.System);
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
	export class BackupList {
	    dir: string;
	    items: config.Backup[];
	
	    static createFrom(source: any = {}) {
	        return new BackupList(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dir = source["dir"];
	        this.items = this.convertValues(source["items"], config.Backup);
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
	export class Call {
	    sql: string;
	    asks: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Call(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sql = source["sql"];
	        this.asks = source["asks"];
	    }
	}
	export class CellValue {
	    column: string;
	    value: any;
	
	    static createFrom(source: any = {}) {
	        return new CellValue(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.column = source["column"];
	        this.value = source["value"];
	    }
	}
	export class ColumnTotals {
	    count: any;
	    sum: any;
	    min: any;
	    max: any;
	
	    static createFrom(source: any = {}) {
	        return new ColumnTotals(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.count = source["count"];
	        this.sum = source["sum"];
	        this.min = source["min"];
	        this.max = source["max"];
	    }
	}
	export class ColumnValue {
	    column: string;
	    value?: string;
	
	    static createFrom(source: any = {}) {
	        return new ColumnValue(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.column = source["column"];
	        this.value = source["value"];
	    }
	}
	export class CompareReport {
	    items: compare.Item[];
	    skipped: number;
	    warning: string;
	
	    static createFrom(source: any = {}) {
	        return new CompareReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], compare.Item);
	        this.skipped = source["skipped"];
	        this.warning = source["warning"];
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
	export class CompareSource {
	    connId: string;
	    script: string;
	
	    static createFrom(source: any = {}) {
	        return new CompareSource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connId = source["connId"];
	        this.script = source["script"];
	    }
	}
	export class CompileOutcome {
	    kind: string;
	    name: string;
	    error: string;
	    skipped: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CompileOutcome(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.error = source["error"];
	        this.skipped = source["skipped"];
	    }
	}
	export class CompileReport {
	    outcomes: CompileOutcome[];
	    stopped: string;
	
	    static createFrom(source: any = {}) {
	        return new CompileReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.outcomes = this.convertValues(source["outcomes"], CompileOutcome);
	        this.stopped = source["stopped"];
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
	export class HistoryResult {
	    saved: string;
	    reason: string;
	
	    static createFrom(source: any = {}) {
	        return new HistoryResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.saved = source["saved"];
	        this.reason = source["reason"];
	    }
	}
	export class SQLError {
	    message: string;
	    sqlCode: number;
	    gdsCode: number;
	    sqlState: string;
	    offset: number;
	
	    static createFrom(source: any = {}) {
	        return new SQLError(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.message = source["message"];
	        this.sqlCode = source["sqlCode"];
	        this.gdsCode = source["gdsCode"];
	        this.sqlState = source["sqlState"];
	        this.offset = source["offset"];
	    }
	}
	export class CompileResult {
	    error?: SQLError;
	    part: number;
	    routine?: meta.Routine;
	    history: HistoryResult;
	
	    static createFrom(source: any = {}) {
	        return new CompileResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.error = this.convertValues(source["error"], SQLError);
	        this.part = source["part"];
	        this.routine = this.convertValues(source["routine"], meta.Routine);
	        this.history = this.convertValues(source["history"], HistoryResult);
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
	export class Completion {
	    from: number;
	    items: complete.Item[];
	    loading: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Completion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.from = source["from"];
	        this.items = this.convertValues(source["items"], complete.Item);
	        this.loading = source["loading"];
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
	export class ServerInfo {
	    version: string;
	    ods: string;
	    charset: string;
	    cipher: string;
	
	    static createFrom(source: any = {}) {
	        return new ServerInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.ods = source["ods"];
	        this.charset = source["charset"];
	        this.cipher = source["cipher"];
	    }
	}
	export class Connection {
	    id: string;
	    profileId: string;
	    name: string;
	    env: string;
	    readOnly: boolean;
	    server: ServerInfo;
	    txMode: string;
	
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
	        this.txMode = source["txMode"];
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
	export class CountResult {
	    rows: any;
	    error?: SQLError;
	
	    static createFrom(source: any = {}) {
	        return new CountResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rows = source["rows"];
	        this.error = this.convertValues(source["error"], SQLError);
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
	export class DataColumn {
	    field: string;
	    editable: boolean;
	    key: boolean;
	    binary: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DataColumn(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.field = source["field"];
	        this.editable = source["editable"];
	        this.key = source["key"];
	        this.binary = source["binary"];
	    }
	}
	export class LookupColumn {
	    index: number;
	    ref: string;
	
	    static createFrom(source: any = {}) {
	        return new LookupColumn(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.ref = source["ref"];
	    }
	}
	export class Lookup {
	    table: string;
	    columns: LookupColumn[];
	
	    static createFrom(source: any = {}) {
	        return new Lookup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.table = source["table"];
	        this.columns = this.convertValues(source["columns"], LookupColumn);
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
	export class DataSource {
	    table: string;
	    sql: string;
	    columns: DataColumn[];
	    key: string[];
	    readOnly: string;
	    lookups: Lookup[];
	
	    static createFrom(source: any = {}) {
	        return new DataSource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.table = source["table"];
	        this.sql = source["sql"];
	        this.columns = this.convertValues(source["columns"], DataColumn);
	        this.key = source["key"];
	        this.readOnly = source["readOnly"];
	        this.lookups = this.convertValues(source["lookups"], Lookup);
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
	export class ParamHint {
	    param: string;
	    name: string;
	    type: string;
	    default: string;
	    hasValue: boolean;
	    value?: string;
	
	    static createFrom(source: any = {}) {
	        return new ParamHint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.param = source["param"];
	        this.name = source["name"];
	        this.type = source["type"];
	        this.default = source["default"];
	        this.hasValue = source["hasValue"];
	        this.value = source["value"];
	    }
	}
	export class DebugProgram {
	    source: string;
	    lines: number[];
	    outputs: string[];
	    params: ParamHint[];
	
	    static createFrom(source: any = {}) {
	        return new DebugProgram(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	        this.lines = source["lines"];
	        this.outputs = source["outputs"];
	        this.params = this.convertValues(source["params"], ParamHint);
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
	export class DebugSource {
	    source: string;
	    lines: number[];
	
	    static createFrom(source: any = {}) {
	        return new DebugSource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	        this.lines = source["lines"];
	    }
	}
	export class DebugStarted {
	    program: DebugProgram;
	    state: stepper.State;
	
	    static createFrom(source: any = {}) {
	        return new DebugStarted(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.program = this.convertValues(source["program"], DebugProgram);
	        this.state = this.convertValues(source["state"], stepper.State);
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
	export class DebugTarget {
	    kind: string;
	    package: string;
	    name: string;
	    block: string;
	
	    static createFrom(source: any = {}) {
	        return new DebugTarget(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.package = source["package"];
	        this.name = source["name"];
	        this.block = source["block"];
	    }
	}
	export class DomainInfo {
	    name: string;
	    type: ddl.TypeSpec;
	
	    static createFrom(source: any = {}) {
	        return new DomainInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.type = this.convertValues(source["type"], ddl.TypeSpec);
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
	export class ExecResult {
	    result: query.Result;
	    error?: SQLError;
	
	    static createFrom(source: any = {}) {
	        return new ExecResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.result = this.convertValues(source["result"], query.Result);
	        this.error = this.convertValues(source["error"], SQLError);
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
	export class ExplorerMember {
	    kind: string;
	    name: string;
	    private: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ExplorerMember(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.private = source["private"];
	    }
	}
	export class ExplorerItem {
	    name: string;
	    system: boolean;
	    inactive: boolean;
	    detail: string;
	    members?: ExplorerMember[];
	
	    static createFrom(source: any = {}) {
	        return new ExplorerItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.system = source["system"];
	        this.inactive = source["inactive"];
	        this.detail = source["detail"];
	        this.members = this.convertValues(source["members"], ExplorerMember);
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
	
	
	
	export class ExportOptions {
	    format: string;
	    dateFormat: string;
	    decimalMark: string;
	
	    static createFrom(source: any = {}) {
	        return new ExportOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.format = source["format"];
	        this.dateFormat = source["dateFormat"];
	        this.decimalMark = source["decimalMark"];
	    }
	}
	export class ExportResult {
	    path: string;
	    rows: number;
	    shortened: number;
	    canceled: boolean;
	    error: string;
	    tx: query.TxState;
	
	    static createFrom(source: any = {}) {
	        return new ExportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.rows = source["rows"];
	        this.shortened = source["shortened"];
	        this.canceled = source["canceled"];
	        this.error = source["error"];
	        this.tx = this.convertValues(source["tx"], query.TxState);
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
	export class ExtractOptions {
	    grants: boolean;
	    toFile: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ExtractOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.grants = source["grants"];
	        this.toFile = source["toFile"];
	    }
	}
	export class Extracted {
	    text: string;
	    path: string;
	    warnings: string[];
	
	    static createFrom(source: any = {}) {
	        return new Extracted(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.path = source["path"];
	        this.warnings = source["warnings"];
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
	export class FileValue {
	    column: string;
	    token: string;
	
	    static createFrom(source: any = {}) {
	        return new FileValue(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.column = source["column"];
	        this.token = source["token"];
	    }
	}
	export class FilterCond {
	    or: boolean;
	    column: string;
	    kind: string;
	    op: string;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new FilterCond(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.or = source["or"];
	        this.column = source["column"];
	        this.kind = source["kind"];
	        this.op = source["op"];
	        this.value = source["value"];
	    }
	}
	export class GrantInput {
	    kind: string;
	    grantee: string;
	    privileges: string[];
	    option: boolean;
	
	    static createFrom(source: any = {}) {
	        return new GrantInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.grantee = source["grantee"];
	        this.privileges = source["privileges"];
	        this.option = source["option"];
	    }
	}
	export class GrantRow {
	    kind: string;
	    grantee: string;
	    privileges: string[];
	    option: boolean;
	    grantors: string[];
	
	    static createFrom(source: any = {}) {
	        return new GrantRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.grantee = source["grantee"];
	        this.privileges = source["privileges"];
	        this.option = source["option"];
	        this.grantors = source["grantors"];
	    }
	}
	export class HistoryFilter {
	    text: string;
	    all: boolean;
	    from: string;
	    to: string;
	    unique: boolean;
	
	    static createFrom(source: any = {}) {
	        return new HistoryFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.all = source["all"];
	        this.from = source["from"];
	        this.to = source["to"];
	        this.unique = source["unique"];
	    }
	}
	export class HistoryItem {
	    entry: config.HistoryEntry;
	    profile: string;
	
	    static createFrom(source: any = {}) {
	        return new HistoryItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.entry = this.convertValues(source["entry"], config.HistoryEntry);
	        this.profile = source["profile"];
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
	export class HistoryPage {
	    items: HistoryItem[];
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new HistoryPage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], HistoryItem);
	        this.total = source["total"];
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
	export class HistoryPlan {
	    create: boolean;
	    sql: string;
	
	    static createFrom(source: any = {}) {
	        return new HistoryPlan(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.create = source["create"];
	        this.sql = source["sql"];
	    }
	}
	
	export class ImportTarget {
	    table: string;
	    fields: importer.Field[];
	    key: string[];
	    generators: string[];
	
	    static createFrom(source: any = {}) {
	        return new ImportTarget(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.table = source["table"];
	        this.fields = this.convertValues(source["fields"], importer.Field);
	        this.key = source["key"];
	        this.generators = source["generators"];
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
	export class IndexRow {
	    name: string;
	    unique: boolean;
	    descending: boolean;
	    active: boolean;
	    fields: string;
	    condition: string;
	    constraint: string;
	    description: string;
	    statistics?: number;
	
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
	        this.statistics = source["statistics"];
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
	
	
	export class LookupResult {
	    columns: query.Column[];
	    rows: any[][];
	    more: boolean;
	    current: any[];
	    error?: SQLError;
	
	    static createFrom(source: any = {}) {
	        return new LookupResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.columns = this.convertValues(source["columns"], query.Column);
	        this.rows = source["rows"];
	        this.more = source["more"];
	        this.current = source["current"];
	        this.error = this.convertValues(source["error"], SQLError);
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
	export class ObjectCard {
	    system: boolean;
	    value: string;
	    valueError: string;
	    message: string;
	    table: string;
	    active: boolean;
	    constraint: string;
	    statistics?: number;
	
	    static createFrom(source: any = {}) {
	        return new ObjectCard(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.system = source["system"];
	        this.value = source["value"];
	        this.valueError = source["valueError"];
	        this.message = source["message"];
	        this.table = source["table"];
	        this.active = source["active"];
	        this.constraint = source["constraint"];
	        this.statistics = source["statistics"];
	    }
	}
	export class ObjectGrants {
	    rows: GrantRow[];
	    script: string;
	    allowed: string[];
	
	    static createFrom(source: any = {}) {
	        return new ObjectGrants(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rows = this.convertValues(source["rows"], GrantRow);
	        this.script = source["script"];
	        this.allowed = source["allowed"];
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
	export class ObjectHistory {
	    available: boolean;
	    error: string;
	    versions: history.Version[];
	    current: string[];
	
	    static createFrom(source: any = {}) {
	        return new ObjectHistory(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.error = source["error"];
	        this.versions = this.convertValues(source["versions"], history.Version);
	        this.current = source["current"];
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
	export class ObjectMarks {
	    objects: number[];
	    domains: number[];
	
	    static createFrom(source: any = {}) {
	        return new ObjectMarks(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.objects = source["objects"];
	        this.domains = source["domains"];
	    }
	}
	export class ObjectPlan {
	    plan: ddl.Plan;
	    script: string;
	
	    static createFrom(source: any = {}) {
	        return new ObjectPlan(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.plan = this.convertValues(source["plan"], ddl.Plan);
	        this.script = source["script"];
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
	export class ObjectRef {
	    kind: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new ObjectRef(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	    }
	}
	export class OrphansResult {
	    count: number;
	    error?: SQLError;
	
	    static createFrom(source: any = {}) {
	        return new OrphansResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.count = source["count"];
	        this.error = this.convertValues(source["error"], SQLError);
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
	export class Page {
	    rows: any[][];
	    more: boolean;
	    analysis?: query.Analysis;
	
	    static createFrom(source: any = {}) {
	        return new Page(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rows = source["rows"];
	        this.more = source["more"];
	        this.analysis = this.convertValues(source["analysis"], query.Analysis);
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
	
	export class PartPlace {
	    part: number;
	    start: number;
	    end: number;
	
	    static createFrom(source: any = {}) {
	        return new PartPlace(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.part = source["part"];
	        this.start = source["start"];
	        this.end = source["end"];
	    }
	}
	export class PickedFile {
	    token: string;
	    name: string;
	    size: number;
	
	    static createFrom(source: any = {}) {
	        return new PickedFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.token = source["token"];
	        this.name = source["name"];
	        this.size = source["size"];
	    }
	}
	export class PlanResult {
	    plan: string;
	    error?: SQLError;
	    tx: query.TxState;
	
	    static createFrom(source: any = {}) {
	        return new PlanResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.plan = source["plan"];
	        this.error = this.convertValues(source["error"], SQLError);
	        this.tx = this.convertValues(source["tx"], query.TxState);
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
	    requireCrypt: boolean;
	    tx: config.Tx;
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
	        this.requireCrypt = source["requireCrypt"];
	        this.tx = this.convertValues(source["tx"], config.Tx);
	        this.hasPassword = source["hasPassword"];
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
	    requireCrypt: boolean;
	    tx: config.Tx;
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
	        this.requireCrypt = source["requireCrypt"];
	        this.tx = this.convertValues(source["tx"], config.Tx);
	        this.hasPassword = source["hasPassword"];
	        this.password = source["password"];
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
	export class TriggerRow {
	    name: string;
	    type: string;
	    phase: string;
	    events: string[];
	    position: number;
	    active: boolean;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new TriggerRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.type = source["type"];
	        this.phase = source["phase"];
	        this.events = source["events"];
	        this.position = source["position"];
	        this.active = source["active"];
	        this.description = source["description"];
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
	export class RestoreNews {
	    done: boolean;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new RestoreNews(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.done = source["done"];
	        this.error = source["error"];
	    }
	}
	export class RoutineCheck {
	    changed: boolean;
	    server?: meta.Routine;
	
	    static createFrom(source: any = {}) {
	        return new RoutineCheck(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.changed = source["changed"];
	        this.server = this.convertValues(source["server"], meta.Routine);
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
	export class RowConflict {
	    edit: number;
	    now: CellValue[];
	
	    static createFrom(source: any = {}) {
	        return new RowConflict(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.edit = source["edit"];
	        this.now = this.convertValues(source["now"], CellValue);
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
	export class RowEdit {
	    op: string;
	    key: ColumnValue[];
	    values: ColumnValue[];
	    was: CellValue[];
	    files?: FileValue[];
	
	    static createFrom(source: any = {}) {
	        return new RowEdit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.op = source["op"];
	        this.key = this.convertValues(source["key"], ColumnValue);
	        this.values = this.convertValues(source["values"], ColumnValue);
	        this.was = this.convertValues(source["was"], CellValue);
	        this.files = this.convertValues(source["files"], FileValue);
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
	export class RunPlan {
	    sql: string;
	    start: number;
	    end: number;
	    params: string[];
	    error: string;
	    endsTx: string;
	
	    static createFrom(source: any = {}) {
	        return new RunPlan(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sql = source["sql"];
	        this.start = source["start"];
	        this.end = source["end"];
	        this.params = source["params"];
	        this.error = source["error"];
	        this.endsTx = source["endsTx"];
	    }
	}
	
	export class SaveResult {
	    applied: number;
	    failed: number;
	    error?: SQLError;
	    conflicts: RowConflict[];
	    unknown: boolean;
	    tx: query.TxState;
	
	    static createFrom(source: any = {}) {
	        return new SaveResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.applied = source["applied"];
	        this.failed = source["failed"];
	        this.error = this.convertValues(source["error"], SQLError);
	        this.conflicts = this.convertValues(source["conflicts"], RowConflict);
	        this.unknown = source["unknown"];
	        this.tx = this.convertValues(source["tx"], query.TxState);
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
	export class ScriptFile {
	    path: string;
	    name: string;
	    text: string;
	    encoding: string;
	
	    static createFrom(source: any = {}) {
	        return new ScriptFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.text = source["text"];
	        this.encoding = source["encoding"];
	    }
	}
	export class ScriptItem {
	    start: number;
	    end: number;
	    kind: string;
	    preview: string;
	    note: string;
	
	    static createFrom(source: any = {}) {
	        return new ScriptItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.start = source["start"];
	        this.end = source["end"];
	        this.kind = source["kind"];
	        this.preview = source["preview"];
	        this.note = source["note"];
	    }
	}
	export class ScriptPlan {
	    items: ScriptItem[];
	    summary: script.Summary;
	
	    static createFrom(source: any = {}) {
	        return new ScriptPlan(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], ScriptItem);
	        this.summary = this.convertValues(source["summary"], script.Summary);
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
	export class SearchResult {
	    connId: string;
	    kind: string;
	    name: string;
	    part: string;
	    hits: search.Hit[];
	    total: number;
	    lines: number;
	
	    static createFrom(source: any = {}) {
	        return new SearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connId = source["connId"];
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.part = source["part"];
	        this.hits = this.convertValues(source["hits"], search.Hit);
	        this.total = source["total"];
	        this.lines = source["lines"];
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
	
	export class SortKey {
	    column: string;
	    desc: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SortKey(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.column = source["column"];
	        this.desc = source["desc"];
	    }
	}
	export class SyncScript {
	    text: string;
	    statements: number;
	    dangerous: number;
	    blocked: string[];
	    warnings: string[];
	    warning: string;
	
	    static createFrom(source: any = {}) {
	        return new SyncScript(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.statements = source["statements"];
	        this.dangerous = source["dangerous"];
	        this.blocked = source["blocked"];
	        this.warnings = source["warnings"];
	        this.warning = source["warning"];
	    }
	}
	export class TableEditorInfo {
	    major: number;
	    charset: string;
	    readOnly: boolean;
	    types: ddl.TypeInfo[];
	    domains: DomainInfo[];
	    charsets: meta.Charset[];
	    tables: string[];
	
	    static createFrom(source: any = {}) {
	        return new TableEditorInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.major = source["major"];
	        this.charset = source["charset"];
	        this.readOnly = source["readOnly"];
	        this.types = this.convertValues(source["types"], ddl.TypeInfo);
	        this.domains = this.convertValues(source["domains"], DomainInfo);
	        this.charsets = this.convertValues(source["charsets"], meta.Charset);
	        this.tables = source["tables"];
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
	export class TablePlan {
	    plan: ddl.Plan;
	    script: string;
	    changed: boolean;
	    server?: ddl.Table;
	
	    static createFrom(source: any = {}) {
	        return new TablePlan(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.plan = this.convertValues(source["plan"], ddl.Plan);
	        this.script = source["script"];
	        this.changed = source["changed"];
	        this.server = this.convertValues(source["server"], ddl.Table);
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
	export class TableRestore {
	    plan: TablePlan;
	    lost: string[];
	
	    static createFrom(source: any = {}) {
	        return new TableRestore(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.plan = this.convertValues(source["plan"], TablePlan);
	        this.lost = source["lost"];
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
	export class TextEdit {
	    start: number;
	    end: number;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new TextEdit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.start = source["start"];
	        this.end = source["end"];
	        this.text = source["text"];
	    }
	}
	export class TotalsResult {
	    columns: ColumnTotals[];
	    error?: SQLError;
	
	    static createFrom(source: any = {}) {
	        return new TotalsResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.columns = this.convertValues(source["columns"], ColumnTotals);
	        this.error = this.convertValues(source["error"], SQLError);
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
	
	export class UpdateCheck {
	    latest: string;
	    newer: boolean;
	    known: boolean;
	
	    static createFrom(source: any = {}) {
	        return new UpdateCheck(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.latest = source["latest"];
	        this.newer = source["newer"];
	        this.known = source["known"];
	    }
	}

}

export namespace compare {
	
	export class Item {
	    kind: string;
	    name: string;
	    status: string;
	    source: string;
	    target: string;
	    details: string[];
	
	    static createFrom(source: any = {}) {
	        return new Item(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.status = source["status"];
	        this.source = source["source"];
	        this.target = source["target"];
	        this.details = source["details"];
	    }
	}
	export class Options {
	    kinds: string[];
	    ignorePositions: boolean;
	    descriptions: boolean;
	    safeTypes: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Options(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kinds = source["kinds"];
	        this.ignorePositions = source["ignorePositions"];
	        this.descriptions = source["descriptions"];
	        this.safeTypes = source["safeTypes"];
	    }
	}

}

export namespace complete {
	
	export class Definition {
	    kind: string;
	    name: string;
	    offset: number;
	    member: string;
	    memberKind: string;
	
	    static createFrom(source: any = {}) {
	        return new Definition(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.offset = source["offset"];
	        this.member = source["member"];
	        this.memberKind = source["memberKind"];
	    }
	}
	export class Item {
	    label: string;
	    kind: string;
	    detail: string;
	    insert: string;
	    snippet: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Item(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.label = source["label"];
	        this.kind = source["kind"];
	        this.detail = source["detail"];
	        this.insert = source["insert"];
	        this.snippet = source["snippet"];
	    }
	}

}

export namespace config {
	
	export class Backup {
	    name: string;
	    // Go type: time
	    time: any;
	    size: number;
	
	    static createFrom(source: any = {}) {
	        return new Backup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.time = this.convertValues(source["time"], null);
	        this.size = source["size"];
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
	export class CodeFont {
	    family: string;
	    size: number;
	    ligatures: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CodeFont(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.family = source["family"];
	        this.size = source["size"];
	        this.ligatures = source["ligatures"];
	    }
	}
	export class DraftTab {
	    title: string;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new DraftTab(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.text = source["text"];
	    }
	}
	export class RoutineDraft {
	    stamp: string;
	    parts: string[];
	    form?: string;
	
	    static createFrom(source: any = {}) {
	        return new RoutineDraft(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.stamp = source["stamp"];
	        this.parts = source["parts"];
	        this.form = source["form"];
	    }
	}
	export class ScriptDraft {
	    path: string;
	    encoding: string;
	    edited: boolean;
	    text: string;
	    saved?: string;
	
	    static createFrom(source: any = {}) {
	        return new ScriptDraft(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.encoding = source["encoding"];
	        this.edited = source["edited"];
	        this.text = source["text"];
	        this.saved = source["saved"];
	    }
	}
	export class Draft {
	    id: string;
	    type?: string;
	    open?: boolean;
	    kind?: string;
	    name?: string;
	    script?: ScriptDraft;
	    routine?: RoutineDraft;
	    title: string;
	    tabs?: DraftTab[];
	    active: number;
	    text?: string;
	
	    static createFrom(source: any = {}) {
	        return new Draft(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.type = source["type"];
	        this.open = source["open"];
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.script = this.convertValues(source["script"], ScriptDraft);
	        this.routine = this.convertValues(source["routine"], RoutineDraft);
	        this.title = source["title"];
	        this.tabs = this.convertValues(source["tabs"], DraftTab);
	        this.active = source["active"];
	        this.text = source["text"];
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
	
	export class ExecStats {
	    reads: number;
	    writes: number;
	    fetches: number;
	    marks: number;
	    seqReads: number;
	    idxReads: number;
	    inserts: number;
	    updates: number;
	    deletes: number;
	
	    static createFrom(source: any = {}) {
	        return new ExecStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.reads = source["reads"];
	        this.writes = source["writes"];
	        this.fetches = source["fetches"];
	        this.marks = source["marks"];
	        this.seqReads = source["seqReads"];
	        this.idxReads = source["idxReads"];
	        this.inserts = source["inserts"];
	        this.updates = source["updates"];
	        this.deletes = source["deletes"];
	    }
	}
	export class Favorite {
	    profile: string;
	    kind: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new Favorite(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.profile = source["profile"];
	        this.kind = source["kind"];
	        this.name = source["name"];
	    }
	}
	export class GridFont {
	    family: string;
	    size: number;
	
	    static createFrom(source: any = {}) {
	        return new GridFont(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.family = source["family"];
	        this.size = source["size"];
	    }
	}
	export class HistoryEntry {
	    // Go type: time
	    time: any;
	    sql: string;
	    elapsedMs: number;
	    rows: number;
	    error?: string;
	    stats?: ExecStats;
	
	    static createFrom(source: any = {}) {
	        return new HistoryEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = this.convertValues(source["time"], null);
	        this.sql = source["sql"];
	        this.elapsedMs = source["elapsedMs"];
	        this.rows = source["rows"];
	        this.error = source["error"];
	        this.stats = this.convertValues(source["stats"], ExecStats);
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
	
	
	export class Snippet {
	    name: string;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new Snippet(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.text = source["text"];
	    }
	}
	export class Settings {
	    theme: string;
	    scale: number;
	    codeFont: CodeFont;
	    gridFont: GridFont;
	    dateFormat: string;
	    decimalMark: string;
	    triggerView: string;
	    endIdleTx: boolean;
	    panels: Record<string, number>;
	    favorites: Favorite[];
	    snippets: Snippet[];
	    backupsOff: boolean;
	    backupDir: string;
	
	    static createFrom(source: any = {}) {
	        return new Settings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.theme = source["theme"];
	        this.scale = source["scale"];
	        this.codeFont = this.convertValues(source["codeFont"], CodeFont);
	        this.gridFont = this.convertValues(source["gridFont"], GridFont);
	        this.dateFormat = source["dateFormat"];
	        this.decimalMark = source["decimalMark"];
	        this.triggerView = source["triggerView"];
	        this.endIdleTx = source["endIdleTx"];
	        this.panels = source["panels"];
	        this.favorites = this.convertValues(source["favorites"], Favorite);
	        this.snippets = this.convertValues(source["snippets"], Snippet);
	        this.backupsOff = source["backupsOff"];
	        this.backupDir = source["backupDir"];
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
	
	export class Tx {
	    isolation?: string;
	    noWait?: boolean;
	    lockTimeout?: number;
	    ddlLockTimeout?: number;
	
	    static createFrom(source: any = {}) {
	        return new Tx(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.isolation = source["isolation"];
	        this.noWait = source["noWait"];
	        this.lockTimeout = source["lockTimeout"];
	        this.ddlLockTimeout = source["ddlLockTimeout"];
	    }
	}

}

export namespace ddl {
	
	export class Check {
	    name: string;
	    condition: string;
	
	    static createFrom(source: any = {}) {
	        return new Check(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.condition = source["condition"];
	    }
	}
	export class Identity {
	    always: boolean;
	    start: number;
	    increment: number;
	    restart?: number;
	
	    static createFrom(source: any = {}) {
	        return new Identity(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.always = source["always"];
	        this.start = source["start"];
	        this.increment = source["increment"];
	        this.restart = source["restart"];
	    }
	}
	export class TypeSpec {
	    name: string;
	    length: number;
	    precision: number;
	    scale: number;
	    subType: string;
	    segment: number;
	    charset: string;
	
	    static createFrom(source: any = {}) {
	        return new TypeSpec(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.length = source["length"];
	        this.precision = source["precision"];
	        this.scale = source["scale"];
	        this.subType = source["subType"];
	        this.segment = source["segment"];
	        this.charset = source["charset"];
	    }
	}
	export class Column {
	    name: string;
	    origName: string;
	    domain: string;
	    type: TypeSpec;
	    collation: string;
	    notNull: boolean;
	    default: string;
	    computed: string;
	    identity?: Identity;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new Column(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.origName = source["origName"];
	        this.domain = source["domain"];
	        this.type = this.convertValues(source["type"], TypeSpec);
	        this.collation = source["collation"];
	        this.notNull = source["notNull"];
	        this.default = source["default"];
	        this.computed = source["computed"];
	        this.identity = this.convertValues(source["identity"], Identity);
	        this.description = source["description"];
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
	export class ForeignKey {
	    name: string;
	    columns: string[];
	    refTable: string;
	    refColumns: string[];
	    onUpdate: string;
	    onDelete: string;
	
	    static createFrom(source: any = {}) {
	        return new ForeignKey(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.columns = source["columns"];
	        this.refTable = source["refTable"];
	        this.refColumns = source["refColumns"];
	        this.onUpdate = source["onUpdate"];
	        this.onDelete = source["onDelete"];
	    }
	}
	
	export class Index {
	    name: string;
	    unique: boolean;
	    descending: boolean;
	    active: boolean;
	    columns: string[];
	    expression: string;
	    condition: string;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new Index(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.unique = source["unique"];
	        this.descending = source["descending"];
	        this.active = source["active"];
	        this.columns = source["columns"];
	        this.expression = source["expression"];
	        this.condition = source["condition"];
	        this.description = source["description"];
	    }
	}
	export class Key {
	    name: string;
	    columns: string[];
	
	    static createFrom(source: any = {}) {
	        return new Key(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.columns = source["columns"];
	    }
	}
	export class Statement {
	    sql: string;
	    danger: string;
	
	    static createFrom(source: any = {}) {
	        return new Statement(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sql = source["sql"];
	        this.danger = source["danger"];
	    }
	}
	export class Plan {
	    statements: Statement[];
	    blocked: string[];
	    warnings: string[];
	    steps: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Plan(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.statements = this.convertValues(source["statements"], Statement);
	        this.blocked = source["blocked"];
	        this.warnings = source["warnings"];
	        this.steps = source["steps"];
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
	
	export class Table {
	    name: string;
	    temporary: string;
	    security: string;
	    columns: Column[];
	    primaryKey?: Key;
	    uniques: Key[];
	    foreignKeys: ForeignKey[];
	    checks: Check[];
	    indices: Index[];
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new Table(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.temporary = source["temporary"];
	        this.security = source["security"];
	        this.columns = this.convertValues(source["columns"], Column);
	        this.primaryKey = this.convertValues(source["primaryKey"], Key);
	        this.uniques = this.convertValues(source["uniques"], Key);
	        this.foreignKeys = this.convertValues(source["foreignKeys"], ForeignKey);
	        this.checks = this.convertValues(source["checks"], Check);
	        this.indices = this.convertValues(source["indices"], Index);
	        this.description = source["description"];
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
	export class TypeInfo {
	    name: string;
	    length: boolean;
	    precision: boolean;
	    text: boolean;
	    since: number;
	
	    static createFrom(source: any = {}) {
	        return new TypeInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.length = source["length"];
	        this.precision = source["precision"];
	        this.text = source["text"];
	        this.since = source["since"];
	    }
	}

}

export namespace diag {
	
	export class System {
	    os: string;
	    arch: string;
	    go: string;
	    webView: string;
	
	    static createFrom(source: any = {}) {
	        return new System(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.os = source["os"];
	        this.arch = source["arch"];
	        this.go = source["go"];
	        this.webView = source["webView"];
	    }
	}

}

export namespace fb {
	
	export class Stats {
	    reads: number;
	    writes: number;
	    fetches: number;
	    marks: number;
	    seqReads: number;
	    idxReads: number;
	    inserts: number;
	    updates: number;
	    deletes: number;
	
	    static createFrom(source: any = {}) {
	        return new Stats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.reads = source["reads"];
	        this.writes = source["writes"];
	        this.fetches = source["fetches"];
	        this.marks = source["marks"];
	        this.seqReads = source["seqReads"];
	        this.idxReads = source["idxReads"];
	        this.inserts = source["inserts"];
	        this.updates = source["updates"];
	        this.deletes = source["deletes"];
	    }
	}

}

export namespace fbtypes {
	
	export class ParseFormat {
	    dateOrder: string;
	    decimalComma: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ParseFormat(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dateOrder = source["dateOrder"];
	        this.decimalComma = source["decimalComma"];
	    }
	}
	export class Type {
	    Code: number;
	    SubType: number;
	    Length: number;
	    CharLength: number;
	    Precision: number;
	    Scale: number;
	    SegmentSize: number;
	
	    static createFrom(source: any = {}) {
	        return new Type(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Code = source["Code"];
	        this.SubType = source["SubType"];
	        this.Length = source["Length"];
	        this.CharLength = source["CharLength"];
	        this.Precision = source["Precision"];
	        this.Scale = source["Scale"];
	        this.SegmentSize = source["SegmentSize"];
	    }
	}

}

export namespace history {
	
	export class Source {
	    sql: string;
	    trigger?: meta.TriggerForm;
	    text?: string;
	
	    static createFrom(source: any = {}) {
	        return new Source(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sql = source["sql"];
	        this.trigger = this.convertValues(source["trigger"], meta.TriggerForm);
	        this.text = source["text"];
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
	export class Text {
	    sql: string;
	    charset: string;
	
	    static createFrom(source: any = {}) {
	        return new Text(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sql = source["sql"];
	        this.charset = source["charset"];
	    }
	}
	export class Version {
	    id: number;
	    time: string;
	    user: string;
	    address: string;
	    part: number;
	    size: number;
	    local: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Version(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.time = source["time"];
	        this.user = source["user"];
	        this.address = source["address"];
	        this.part = source["part"];
	        this.size = source["size"];
	        this.local = source["local"];
	    }
	}

}

export namespace importer {
	
	export class Field {
	    name: string;
	    type: string;
	    notNull: boolean;
	    generated: boolean;
	    triggered: boolean;
	    readOnly: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Field(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.type = source["type"];
	        this.notNull = source["notNull"];
	        this.generated = source["generated"];
	        this.triggered = source["triggered"];
	        this.readOnly = source["readOnly"];
	    }
	}
	export class FieldMap {
	    field: string;
	    source: string;
	    column: number;
	    value: string;
	    generator: string;
	
	    static createFrom(source: any = {}) {
	        return new FieldMap(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.field = source["field"];
	        this.source = source["source"];
	        this.column = source["column"];
	        this.value = source["value"];
	        this.generator = source["generator"];
	    }
	}
	export class FileOptions {
	    path: string;
	    label: string;
	    format: string;
	    encoding: string;
	    delimiter: string;
	    quote: boolean;
	    header: boolean;
	    bounds: number[];
	    sheet: string;
	    headerRow: number;
	
	    static createFrom(source: any = {}) {
	        return new FileOptions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.label = source["label"];
	        this.format = source["format"];
	        this.encoding = source["encoding"];
	        this.delimiter = source["delimiter"];
	        this.quote = source["quote"];
	        this.header = source["header"];
	        this.bounds = source["bounds"];
	        this.sheet = source["sheet"];
	        this.headerRow = source["headerRow"];
	    }
	}
	export class Job {
	    table: string;
	    fields: Field[];
	    map: FieldMap[];
	    mode: string;
	    match: string[];
	    batchSize: number;
	    dryRun: boolean;
	    continueOnError: boolean;
	    emptyNull: boolean;
	    clear: boolean;
	    format: fbtypes.ParseFormat;
	
	    static createFrom(source: any = {}) {
	        return new Job(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.table = source["table"];
	        this.fields = this.convertValues(source["fields"], Field);
	        this.map = this.convertValues(source["map"], FieldMap);
	        this.mode = source["mode"];
	        this.match = source["match"];
	        this.batchSize = source["batchSize"];
	        this.dryRun = source["dryRun"];
	        this.continueOnError = source["continueOnError"];
	        this.emptyNull = source["emptyNull"];
	        this.clear = source["clear"];
	        this.format = this.convertValues(source["format"], fbtypes.ParseFormat);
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
	export class Preview {
	    columns: string[];
	    rows: string[][];
	    encoding: string;
	    sheets: string[];
	    problem: string;
	    lines: string[];
	    bounds: number[];
	
	    static createFrom(source: any = {}) {
	        return new Preview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.columns = source["columns"];
	        this.rows = source["rows"];
	        this.encoding = source["encoding"];
	        this.sheets = source["sheets"];
	        this.problem = source["problem"];
	        this.lines = source["lines"];
	        this.bounds = source["bounds"];
	    }
	}

}

export namespace meta {
	
	export class Charset {
	    name: string;
	    collations: string[];
	
	    static createFrom(source: any = {}) {
	        return new Charset(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.collations = source["collations"];
	    }
	}
	export class Compiled {
	    kind: string;
	    name: string;
	    invalid: boolean;
	    noBody: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Compiled(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.invalid = source["invalid"];
	        this.noBody = source["noBody"];
	    }
	}
	export class DepVia {
	    kind: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new DepVia(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	    }
	}
	export class Dependency {
	    kind: string;
	    name: string;
	    fields?: string[];
	    via?: DepVia[];
	    known: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Dependency(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.fields = source["fields"];
	        this.via = this.convertValues(source["via"], DepVia);
	        this.known = source["known"];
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
	export class Dependencies {
	    usedBy: Dependency[];
	    uses: Dependency[];
	
	    static createFrom(source: any = {}) {
	        return new Dependencies(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.usedBy = this.convertValues(source["usedBy"], Dependency);
	        this.uses = this.convertValues(source["uses"], Dependency);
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
	
	export class TriggerType {
	    kind: number;
	    phase: string;
	    events: string[];
	    any: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TriggerType(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.phase = source["phase"];
	        this.events = source["events"];
	        this.any = source["any"];
	    }
	}
	export class TriggerForm {
	    name: string;
	    table: string;
	    active: boolean;
	    type: TriggerType;
	    position: number;
	    security: string;
	
	    static createFrom(source: any = {}) {
	        return new TriggerForm(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.table = source["table"];
	        this.active = source["active"];
	        this.type = this.convertValues(source["type"], TriggerType);
	        this.position = source["position"];
	        this.security = source["security"];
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
	export class SourcePart {
	    title: string;
	    sql: string;
	
	    static createFrom(source: any = {}) {
	        return new SourcePart(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.sql = source["sql"];
	    }
	}
	export class Routine {
	    kind: string;
	    name: string;
	    parts: SourcePart[];
	    trigger?: TriggerForm;
	    text?: string;
	    stamp: string;
	    readOnly: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Routine(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.name = source["name"];
	        this.parts = this.convertValues(source["parts"], SourcePart);
	        this.trigger = this.convertValues(source["trigger"], TriggerForm);
	        this.text = source["text"];
	        this.stamp = source["stamp"];
	        this.readOnly = source["readOnly"];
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

export namespace monitor {
	
	export class Stats {
	    reads: number;
	    writes: number;
	    fetches: number;
	    marks: number;
	    seqReads: number;
	    idxReads: number;
	    inserts: number;
	    updates: number;
	    deletes: number;
	
	    static createFrom(source: any = {}) {
	        return new Stats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.reads = source["reads"];
	        this.writes = source["writes"];
	        this.fetches = source["fetches"];
	        this.marks = source["marks"];
	        this.seqReads = source["seqReads"];
	        this.idxReads = source["idxReads"];
	        this.inserts = source["inserts"];
	        this.updates = source["updates"];
	        this.deletes = source["deletes"];
	    }
	}
	export class Attachment {
	    id: number;
	    state: number;
	    system: boolean;
	    own: boolean;
	    user: string;
	    role: string;
	    address: string;
	    host: string;
	    osUser: string;
	    process: string;
	    pid: number;
	    serverPid: number;
	    protocol: string;
	    client: string;
	    charset: string;
	    since: string;
	    age: number;
	    stats: Stats;
	
	    static createFrom(source: any = {}) {
	        return new Attachment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.state = source["state"];
	        this.system = source["system"];
	        this.own = source["own"];
	        this.user = source["user"];
	        this.role = source["role"];
	        this.address = source["address"];
	        this.host = source["host"];
	        this.osUser = source["osUser"];
	        this.process = source["process"];
	        this.pid = source["pid"];
	        this.serverPid = source["serverPid"];
	        this.protocol = source["protocol"];
	        this.client = source["client"];
	        this.charset = source["charset"];
	        this.since = source["since"];
	        this.age = source["age"];
	        this.stats = this.convertValues(source["stats"], Stats);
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
	export class Database {
	    pageSize: number;
	    pages: number;
	    pageBuffers: number;
	    oldestTransaction: number;
	    oldestActive: number;
	    oldestSnapshot: number;
	    nextTransaction: number;
	    sweepInterval: number;
	    forcedWrites: boolean;
	    readOnly: boolean;
	    backupState: number;
	    created: string;
	    stats: Stats;
	
	    static createFrom(source: any = {}) {
	        return new Database(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pageSize = source["pageSize"];
	        this.pages = source["pages"];
	        this.pageBuffers = source["pageBuffers"];
	        this.oldestTransaction = source["oldestTransaction"];
	        this.oldestActive = source["oldestActive"];
	        this.oldestSnapshot = source["oldestSnapshot"];
	        this.nextTransaction = source["nextTransaction"];
	        this.sweepInterval = source["sweepInterval"];
	        this.forcedWrites = source["forcedWrites"];
	        this.readOnly = source["readOnly"];
	        this.backupState = source["backupState"];
	        this.created = source["created"];
	        this.stats = this.convertValues(source["stats"], Stats);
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
	export class Statement {
	    id: number;
	    attachmentId: number;
	    transactionId: number;
	    state: number;
	    since: string;
	    age: number;
	    sql: string;
	    stats: Stats;
	
	    static createFrom(source: any = {}) {
	        return new Statement(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.attachmentId = source["attachmentId"];
	        this.transactionId = source["transactionId"];
	        this.state = source["state"];
	        this.since = source["since"];
	        this.age = source["age"];
	        this.sql = source["sql"];
	        this.stats = this.convertValues(source["stats"], Stats);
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
	export class Transaction {
	    id: number;
	    attachmentId: number;
	    state: number;
	    since: string;
	    age: number;
	    isolation: string;
	    lockTimeout: number;
	    readOnly: boolean;
	    autoCommit: boolean;
	    oldestActive: number;
	    stats: Stats;
	
	    static createFrom(source: any = {}) {
	        return new Transaction(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.attachmentId = source["attachmentId"];
	        this.state = source["state"];
	        this.since = source["since"];
	        this.age = source["age"];
	        this.isolation = source["isolation"];
	        this.lockTimeout = source["lockTimeout"];
	        this.readOnly = source["readOnly"];
	        this.autoCommit = source["autoCommit"];
	        this.oldestActive = source["oldestActive"];
	        this.stats = this.convertValues(source["stats"], Stats);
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
	export class Snapshot {
	    taken: string;
	    database: Database;
	    attachments: Attachment[];
	    transactions: Transaction[];
	    statements: Statement[];
	
	    static createFrom(source: any = {}) {
	        return new Snapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.taken = source["taken"];
	        this.database = this.convertValues(source["database"], Database);
	        this.attachments = this.convertValues(source["attachments"], Attachment);
	        this.transactions = this.convertValues(source["transactions"], Transaction);
	        this.statements = this.convertValues(source["statements"], Statement);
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
	
	export class StatementText {
	    sql: string;
	    plan: string;
	
	    static createFrom(source: any = {}) {
	        return new StatementText(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sql = source["sql"];
	        this.plan = source["plan"];
	    }
	}
	

}

export namespace query {
	
	export class TableWork {
	    name: string;
	    system: boolean;
	    seqReads: number;
	    idxReads: number;
	    inserts: number;
	    updates: number;
	    deletes: number;
	    backouts: number;
	    purges: number;
	    expunges: number;
	
	    static createFrom(source: any = {}) {
	        return new TableWork(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.system = source["system"];
	        this.seqReads = source["seqReads"];
	        this.idxReads = source["idxReads"];
	        this.inserts = source["inserts"];
	        this.updates = source["updates"];
	        this.deletes = source["deletes"];
	        this.backouts = source["backouts"];
	        this.purges = source["purges"];
	        this.expunges = source["expunges"];
	    }
	}
	export class Analysis {
	    execMs: number;
	    fetchMs: number;
	    stats?: fb.Stats;
	    tables: TableWork[];
	
	    static createFrom(source: any = {}) {
	        return new Analysis(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.execMs = source["execMs"];
	        this.fetchMs = source["fetchMs"];
	        this.stats = this.convertValues(source["stats"], fb.Stats);
	        this.tables = this.convertValues(source["tables"], TableWork);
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
	export class Column {
	    name: string;
	    type: string;
	
	    static createFrom(source: any = {}) {
	        return new Column(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.type = source["type"];
	    }
	}
	export class TxState {
	    active: boolean;
	    dirty: boolean;
	    ddl: boolean;
	    // Go type: time
	    started: any;
	    broken: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TxState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.dirty = source["dirty"];
	        this.ddl = source["ddl"];
	        this.started = this.convertValues(source["started"], null);
	        this.broken = source["broken"];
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
	export class Result {
	    columns: Column[];
	    rows: any[][];
	    more: boolean;
	    affected: number;
	    elapsedMs: number;
	    stats?: fb.Stats;
	    analysis?: Analysis;
	    verb: string;
	    tx: TxState;
	    committedDdl: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Result(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.columns = this.convertValues(source["columns"], Column);
	        this.rows = source["rows"];
	        this.more = source["more"];
	        this.affected = source["affected"];
	        this.elapsedMs = source["elapsedMs"];
	        this.stats = this.convertValues(source["stats"], fb.Stats);
	        this.analysis = this.convertValues(source["analysis"], Analysis);
	        this.verb = source["verb"];
	        this.tx = this.convertValues(source["tx"], TxState);
	        this.committedDdl = source["committedDdl"];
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

export namespace script {
	
	export class DDLCount {
	    op: string;
	    object: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new DDLCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.op = source["op"];
	        this.object = source["object"];
	        this.count = source["count"];
	    }
	}
	export class Summary {
	    statements: number;
	    ddl: DDLCount[];
	    other: number;
	    commits: number;
	    rollbacks: number;
	    ignored: number;
	    unsupported: number;
	
	    static createFrom(source: any = {}) {
	        return new Summary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.statements = source["statements"];
	        this.ddl = this.convertValues(source["ddl"], DDLCount);
	        this.other = source["other"];
	        this.commits = source["commits"];
	        this.rollbacks = source["rollbacks"];
	        this.ignored = source["ignored"];
	        this.unsupported = source["unsupported"];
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

export namespace search {
	
	export class Hit {
	    line: number;
	    column: number;
	    length: number;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new Hit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.line = source["line"];
	        this.column = source["column"];
	        this.length = source["length"];
	        this.text = source["text"];
	    }
	}
	export class Options {
	    text: string;
	    caseSensitive: boolean;
	    wholeWords: boolean;
	    regex: boolean;
	    skipComments: boolean;
	    descriptions: boolean;
	    kinds: string[];
	
	    static createFrom(source: any = {}) {
	        return new Options(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.text = source["text"];
	        this.caseSensitive = source["caseSensitive"];
	        this.wholeWords = source["wholeWords"];
	        this.regex = source["regex"];
	        this.skipComments = source["skipComments"];
	        this.descriptions = source["descriptions"];
	        this.kinds = source["kinds"];
	    }
	}

}

export namespace stepper {
	
	export class Breakpoint {
	    unit: string;
	    line: number;
	
	    static createFrom(source: any = {}) {
	        return new Breakpoint(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.unit = source["unit"];
	        this.line = source["line"];
	    }
	}
	export class Command {
	    mode: string;
	    breakpoints: Breakpoint[];
	    lasting: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Command(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.breakpoints = this.convertValues(source["breakpoints"], Breakpoint);
	        this.lasting = source["lasting"];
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
	export class Variable {
	    name: string;
	    role: string;
	    type: string;
	    value: any;
	    changed: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Variable(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.role = source["role"];
	        this.type = source["type"];
	        this.value = source["value"];
	        this.changed = source["changed"];
	    }
	}
	export class Position {
	    line: number;
	    column: number;
	
	    static createFrom(source: any = {}) {
	        return new Position(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.line = source["line"];
	        this.column = source["column"];
	    }
	}
	export class Place {
	    start: Position;
	    end: Position;
	
	    static createFrom(source: any = {}) {
	        return new Place(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.start = this.convertValues(source["start"], Position);
	        this.end = this.convertValues(source["end"], Position);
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
	export class Frame {
	    name: string;
	    unit: string;
	    at?: Place;
	    vars: Variable[];
	
	    static createFrom(source: any = {}) {
	        return new Frame(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.unit = source["unit"];
	        this.at = this.convertValues(source["at"], Place);
	        this.vars = this.convertValues(source["vars"], Variable);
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
	
	
	export class State {
	    status: string;
	    frames: Frame[];
	    returned?: Variable;
	    note: string;
	    rows: any[][];
	    suspended: number;
	    error: string;
	    handled: boolean;
	    refusal: string;
	    lasting: string;
	    interrupted: boolean;
	    late: boolean;
	
	    static createFrom(source: any = {}) {
	        return new State(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.frames = this.convertValues(source["frames"], Frame);
	        this.returned = this.convertValues(source["returned"], Variable);
	        this.note = source["note"];
	        this.rows = source["rows"];
	        this.suspended = source["suspended"];
	        this.error = source["error"];
	        this.handled = source["handled"];
	        this.refusal = source["refusal"];
	        this.lasting = source["lasting"];
	        this.interrupted = source["interrupted"];
	        this.late = source["late"];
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

