export namespace dto {
	
	export class Condition {
	    field: string;
	    operator: string;
	    value: string;
	    regex: string;
	
	    static createFrom(source: any = {}) {
	        return new Condition(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.field = source["field"];
	        this.operator = source["operator"];
	        this.value = source["value"];
	        this.regex = source["regex"];
	    }
	}
	export class CreateRuleRequest {
	    name: string;
	    description: string;
	    eventIds: number[];
	    conditions: Condition[];
	    severity: string;
	    tags: string[];
	    enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CreateRuleRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.description = source["description"];
	        this.eventIds = source["eventIds"];
	        this.conditions = this.convertValues(source["conditions"], Condition);
	        this.severity = source["severity"];
	        this.tags = source["tags"];
	        this.enabled = source["enabled"];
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
	export class EventListResponse {
	    events: model.EventRecord[];
	    total: number;
	    statistics: model.EventStatistics;
	
	    static createFrom(source: any = {}) {
	        return new EventListResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.events = this.convertValues(source["events"], model.EventRecord);
	        this.total = source["total"];
	        this.statistics = this.convertValues(source["statistics"], model.EventStatistics);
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
	export class EventQueryRequest {
	    eventIds: number[];
	    // Go type: time
	    startTime: any;
	    // Go type: time
	    endTime: any;
	    channels: string[];
	    levels: string[];
	    providers: string[];
	    keywords: string;
	    tags: string[];
	    severities: string[];
	    page: number;
	    pageSize: number;
	    sortField: string;
	    sortOrder: string;
	
	    static createFrom(source: any = {}) {
	        return new EventQueryRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.eventIds = source["eventIds"];
	        this.startTime = this.convertValues(source["startTime"], null);
	        this.endTime = this.convertValues(source["endTime"], null);
	        this.channels = source["channels"];
	        this.levels = source["levels"];
	        this.providers = source["providers"];
	        this.keywords = source["keywords"];
	        this.tags = source["tags"];
	        this.severities = source["severities"];
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.sortField = source["sortField"];
	        this.sortOrder = source["sortOrder"];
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
	export class ExportRequest {
	    eventIds: number[];
	    // Go type: time
	    startTime: any;
	    // Go type: time
	    endTime: any;
	    severities: string[];
	    format: string;
	
	    static createFrom(source: any = {}) {
	        return new ExportRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.eventIds = source["eventIds"];
	        this.startTime = this.convertValues(source["startTime"], null);
	        this.endTime = this.convertValues(source["endTime"], null);
	        this.severities = source["severities"];
	        this.format = source["format"];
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
	export class ExportResult {
	    filename: string;
	    filePath: string;
	
	    static createFrom(source: any = {}) {
	        return new ExportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.filename = source["filename"];
	        this.filePath = source["filePath"];
	    }
	}
	export class ParseFileResponse {
	    fileId: string;
	    eventCount: number;
	    duration: number;
	
	    static createFrom(source: any = {}) {
	        return new ParseFileResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fileId = source["fileId"];
	        this.eventCount = source["eventCount"];
	        this.duration = source["duration"];
	    }
	}
	export class ProcessTreeResponse {
	    tree: model.ProcessTree;
	    totalCount: number;
	
	    static createFrom(source: any = {}) {
	        return new ProcessTreeResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tree = this.convertValues(source["tree"], model.ProcessTree);
	        this.totalCount = source["totalCount"];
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
	export class RuleListResponse {
	    rules: model.Rule[];
	
	    static createFrom(source: any = {}) {
	        return new RuleListResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rules = this.convertValues(source["rules"], model.Rule);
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
	export class SummaryResponse {
	    summary: string;
	
	    static createFrom(source: any = {}) {
	        return new SummaryResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.summary = source["summary"];
	    }
	}
	export class UpdateRuleRequest {
	    name: string;
	    description: string;
	    eventIds: number[];
	    conditions: Condition[];
	    severity: string;
	    tags: string[];
	    enabled?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new UpdateRuleRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.description = source["description"];
	        this.eventIds = source["eventIds"];
	        this.conditions = this.convertValues(source["conditions"], Condition);
	        this.severity = source["severity"];
	        this.tags = source["tags"];
	        this.enabled = source["enabled"];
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

export namespace model {
	
	export class Condition {
	    field: string;
	    operator: string;
	    value: string;
	    regex?: string;
	
	    static createFrom(source: any = {}) {
	        return new Condition(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.field = source["field"];
	        this.operator = source["operator"];
	        this.value = source["value"];
	        this.regex = source["regex"];
	    }
	}
	export class EventRecord {
	    id: string;
	    eventId: number;
	    // Go type: time
	    timeCreated: any;
	    channel: string;
	    level: string;
	    provider: string;
	    computer: string;
	    message: string;
	    rawXml: string;
	    data: Record<string, any>;
	    tags: string[];
	    matchedRules: string[];
	    severity: string;
	    sourceFile: string;
	
	    static createFrom(source: any = {}) {
	        return new EventRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.eventId = source["eventId"];
	        this.timeCreated = this.convertValues(source["timeCreated"], null);
	        this.channel = source["channel"];
	        this.level = source["level"];
	        this.provider = source["provider"];
	        this.computer = source["computer"];
	        this.message = source["message"];
	        this.rawXml = source["rawXml"];
	        this.data = source["data"];
	        this.tags = source["tags"];
	        this.matchedRules = source["matchedRules"];
	        this.severity = source["severity"];
	        this.sourceFile = source["sourceFile"];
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
	export class TimeRange {
	    // Go type: time
	    start: any;
	    // Go type: time
	    end: any;
	
	    static createFrom(source: any = {}) {
	        return new TimeRange(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.start = this.convertValues(source["start"], null);
	        this.end = this.convertValues(source["end"], null);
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
	export class EventStatistics {
	    totalCount: number;
	    byEventId: Record<number, number>;
	    byLevel: Record<string, number>;
	    bySeverity: Record<string, number>;
	    byHour: Record<number, number>;
	    timeRange: TimeRange;
	    highRiskEvents: EventRecord[];
	
	    static createFrom(source: any = {}) {
	        return new EventStatistics(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totalCount = source["totalCount"];
	        this.byEventId = source["byEventId"];
	        this.byLevel = source["byLevel"];
	        this.bySeverity = source["bySeverity"];
	        this.byHour = source["byHour"];
	        this.timeRange = this.convertValues(source["timeRange"], TimeRange);
	        this.highRiskEvents = this.convertValues(source["highRiskEvents"], EventRecord);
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
	export class FileInfo {
	    id: string;
	    name: string;
	    path: string;
	    size: number;
	    // Go type: time
	    uploadedAt: any;
	    eventCount: number;
	    isParsed: boolean;
	
	    static createFrom(source: any = {}) {
	        return new FileInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.path = source["path"];
	        this.size = source["size"];
	        this.uploadedAt = this.convertValues(source["uploadedAt"], null);
	        this.eventCount = source["eventCount"];
	        this.isParsed = source["isParsed"];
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
	export class ProcessNode {
	    processId: number;
	    parentProcessId: number;
	    processName: string;
	    commandLine: string;
	    // Go type: time
	    timeCreated: any;
	    user: string;
	    children: ProcessNode[];
	    eventId: number;
	
	    static createFrom(source: any = {}) {
	        return new ProcessNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.processId = source["processId"];
	        this.parentProcessId = source["parentProcessId"];
	        this.processName = source["processName"];
	        this.commandLine = source["commandLine"];
	        this.timeCreated = this.convertValues(source["timeCreated"], null);
	        this.user = source["user"];
	        this.children = this.convertValues(source["children"], ProcessNode);
	        this.eventId = source["eventId"];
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
	export class ProcessTree {
	    roots: ProcessNode[];
	    totalCount: number;
	
	    static createFrom(source: any = {}) {
	        return new ProcessTree(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.roots = this.convertValues(source["roots"], ProcessNode);
	        this.totalCount = source["totalCount"];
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
	export class ReportStats {
	    totalEvents: number;
	    highRiskCount: number;
	    mediumRiskCount: number;
	    lowRiskCount: number;
	    byEventId: Record<number, number>;
	    byLevel: Record<string, number>;
	    timeRange: TimeRange;
	
	    static createFrom(source: any = {}) {
	        return new ReportStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.totalEvents = source["totalEvents"];
	        this.highRiskCount = source["highRiskCount"];
	        this.mediumRiskCount = source["mediumRiskCount"];
	        this.lowRiskCount = source["lowRiskCount"];
	        this.byEventId = source["byEventId"];
	        this.byLevel = source["byLevel"];
	        this.timeRange = this.convertValues(source["timeRange"], TimeRange);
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
	export class Report {
	    id: string;
	    title: string;
	    // Go type: time
	    generatedAt: any;
	    statistics: ReportStats;
	    events: EventRecord[];
	    summary: string;
	    sourceFile: string;
	
	    static createFrom(source: any = {}) {
	        return new Report(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.generatedAt = this.convertValues(source["generatedAt"], null);
	        this.statistics = this.convertValues(source["statistics"], ReportStats);
	        this.events = this.convertValues(source["events"], EventRecord);
	        this.summary = source["summary"];
	        this.sourceFile = source["sourceFile"];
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
	
	export class Rule {
	    id: string;
	    name: string;
	    description: string;
	    eventIds: number[];
	    conditions: Condition[];
	    severity: string;
	    tags: string[];
	    enabled: boolean;
	    isBuiltin: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Rule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.eventIds = source["eventIds"];
	        this.conditions = this.convertValues(source["conditions"], Condition);
	        this.severity = source["severity"];
	        this.tags = source["tags"];
	        this.enabled = source["enabled"];
	        this.isBuiltin = source["isBuiltin"];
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

