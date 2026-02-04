export namespace trigger_pipeline {
	
	export class BitbucketCreds {
	    username: string;
	    appPassword: string;
	    workspace: string;
	    repoSlug: string;
	    branch: string;
	
	    static createFrom(source: any = {}) {
	        return new BitbucketCreds(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.username = source["username"];
	        this.appPassword = source["appPassword"];
	        this.workspace = source["workspace"];
	        this.repoSlug = source["repoSlug"];
	        this.branch = source["branch"];
	    }
	}

}

