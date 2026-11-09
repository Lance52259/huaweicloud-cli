# UpgradeInstancesVersion

This API is used to upgrade kernel versions of instances in batches. There are three upgrade types: gray upgrade, in-place upgrade, and hot patch update. The earliest version of all selected instances must be earlier than available target versions, and they must support the same upgrade method and action. If gray upgrade is used, all AZs and shards are upgraded by default.
* In-place upgrade: Services are interrupted for about 30 minutes during the in-place upgrade. All nodes in a DB instance are upgraded at a time and you need to stop all services during the upgrade.
* Gray upgrade:
Services are interrupted for 10s during the upgrade of each primary DN or CN. The management plane is upgraded first, and then the data plane from the standby nodes to the primary nodes.
* Auto-commit: All nodes are upgraded at the same time. Services are interrupted for about 10s during the upgrade.
* Rolling upgrade: You can observe service status before committing the upgrade. There are upgrade and commit phases.
1. In the upgrade phase, DB instances can be upgraded by shard or AZ based on the deployment model.
+ Distributed instances are upgraded by shard. When instances are upgraded in batches, all shards are upgraded by default.
+ Centralized instances are upgraded by AZ. When instances are upgraded in batches, all shards are upgraded by default.
2. In the commit phase, you can test services on your instance after the upgrade is complete, and then either commit or roll back the upgrade based on test results.
+ Commit: After the upgrade is complete and services are normal, commit the upgrade.
+ Rollback: When the upgrade is complete and enters the commit phase, you can roll back the instance to the source version as required.
* Hot patch update
* Auto-commit: Hot patches are automatically updated and committed without downtime. Only product bugs are fixed.
* Rollback: Services are not interrupted when the hot patches are rolled back.
* Learn how to [authenticate](#EN-US_TOPIC_0000002013906913) this API.
* Obtain the required [region and endpoint](https://developer.huaweicloud.com/intl/en-us/endpoint).

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/db-upgrade`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --instance_ids.[N]
    required    array<string>    body    **Definition**:
    Instance IDs. Obtain the IDs of the instances that the parameter template can be applied to by referring to [Querying Instances That a Parameter Template Can Be Applied To](#EN-US_TOPIC_0000002014026293).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --upgrade_type
    required    string    body    **Definition**:
    Upgrade type.
    **Constraints**:
    N/A
    **Range**:
    grey: Gray upgrade  inplace: In-place upgrade  hotfix: Hot patch update
    **Default Value**:
    N/A
  --target_version
    optional    string    body    **Definition**:
    Target version that the database is being upgraded to.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --upgrade_action
    optional    string    body    **Definition**:
    Upgrade action.
    **Constraints**:
    N/A
    **Range**:
    upgrade: Rolling upgrade  upgradeAutoCommit: Auto-commit  commit: Commit  rollback: Rollback
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss UpgradeInstancesVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss UpgradeInstancesVersion --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "target_version": "string",
    "upgrade_action": "upgradeAutoCommit",
    "upgrade_type": "inplace"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss UpgradeInstancesVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_ids.[N]
    array<string>    **Definition**:
    Job ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  succeeded_num
    integer    **Definition**:
    Number of instances whose task requests are submitted successfully.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  failed_num
    integer    **Definition**:
    Number of instances whose task requests fail to be submitted.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  failed_instance_ids.[N]
    array<string>    **Definition**:
    IDs of instances whose task requests fail to be submitted.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  error_messages.[N]
    array<string>    **Definition**:
    List of error information about task submission failures.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "error_messages": [
    "Example"
  ],
  "failed_instance_ids": [
    "cc0ae5c47bf94834bf9e44138f7f995ain14"
  ],
  "failed_num": 1,
  "job_ids": [
    "2b414788a6004883a02390e2eb0ea227",
    "aa414788a6004883a02390e2eb0ea228"
  ],
  "succeeded_num": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
