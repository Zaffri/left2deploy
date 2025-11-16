# Left2Deploy

A tool that highlights the changes in a specific deployment. It inspects details from the commits between the last deployed version and the target version. It relies on a `LAST_DEPLOYMENT_VARIABLE` being set in your repo; it should be updated during your deployment worflow. This version needs to be a GitHub tag or commit hash.
