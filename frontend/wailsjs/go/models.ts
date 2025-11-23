export namespace main {
	
	export class RepoSearchResult {
	    name: string;
	    lastDeployedVersion: string;
	
	    static createFrom(source: any = {}) {
	        return new RepoSearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.lastDeployedVersion = source["lastDeployedVersion"];
	    }
	}

}

