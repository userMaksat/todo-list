export namespace store {

	export class Query {
	    status: string;
	    due: string;
	    sort: string;

	    static createFrom(source: any = {}) {
	        return new Query(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.due = source["due"];
	        this.sort = source["sort"];
	    }
	}

	export class Task {
	    id: number;
	    title: string;
	    priority: string;
	    status: string;
	    deadline: number;

	    static createFrom(source: any = {}) {
	        return new Task(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.priority = source["priority"];
	        this.status = source["status"];
	        this.deadline = source["deadline"];
	    }
	}

}
