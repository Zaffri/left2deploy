export namespace core {
	
	export class RepoSearchResult {
	    name: string;
	    lastDeployedVersion: string;
	    latestVersion: string;
	    targetVersion: string;
	    untaggedCommits: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RepoSearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.lastDeployedVersion = source["lastDeployedVersion"];
	        this.latestVersion = source["latestVersion"];
	        this.targetVersion = source["targetVersion"];
	        this.untaggedCommits = source["untaggedCommits"];
	    }
	}

}

