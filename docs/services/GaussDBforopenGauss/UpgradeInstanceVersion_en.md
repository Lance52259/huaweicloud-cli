# UpgradeInstanceVersion

This API is used to upgrade kernel version of a DB instance. There are three upgrade types: in-place upgrade, gray upgrade, and hot patch update.
* In-place upgrade
Services are interrupted for about 30 minutes during the in-place upgrade. All nodes in a DB instance are upgraded at a time and you need to stop all services during the upgrade.
* Gray upgrade
Services are interrupted for 10s during the upgrade of each primary DN or CN. The management plane is upgraded first, and then the data plane from the standby nodes to the primary nodes. You can select auto-commit after the upgrade or perform a rolling upgrade.
* Auto-commit: All nodes are upgraded at the same time. Services are interrupted for about 10s during the upgrade.
* Rolling upgrade: You can observe service status before committing the upgrade. There are upgrade and commit phases.
1. In the upgrade phase, DB instances can be upgraded by shard or AZ based on the deployment model.
+ Distributed instances are upgraded by shard.
+ Centralized instances are upgraded by AZ.
2. In the commit phase, you can test services on your instance after the upgrade is complete, and then either commit or roll back the upgrade based on test results.
+ Commit: After the upgrade is complete and services are normal, commit the upgrade.
+ Rollback: When the upgrade is complete and enters the commit phase, you can roll back the instance to the source version as required.
* Hot patch update
* Auto-commit: Hot patches are automatically updated and committed without downtime.
* Rollback: Services are not interrupted when the hot patches are rolled back.
* Learn how to [authenticate](#EN-US_TOPIC_0000002013906913) this API.
* Obtain the required [region and endpoint](https://developer.huaweicloud.com/intl/en-us/endpoint).

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3.1/{{project_id}}/instances/{{instance_id}}/db-upgrade`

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
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --upgrade_type
    required    string    body    **Definition**:
    Instance upgrade type. The value is case-sensitive.
    **Constraints**:
    N/A
    **Range**:
    - inplace：in-place upgrade
    - grey：gray upgrade
    - hotfix：hot patch installation
    
    **Default Value**:
      N/A
  --target_version
    optional    string    body    **Definition**:
    Target version that the instance will be upgraded to.
    **Constraints**:
    - In a hot patch installation scenario, multiple hot patch versions can be configured.
    
    **Range**:
    N/A
    **Default Value**:
    N/A
  --upgrade_action
    optional    string    body    **Definition**:
    Instance upgrade action. The value is case-sensitive.
    For the in-place upgrade, this parameter is optional.
    For the gray upgrade, this parameter can be set to upgradeAutoCommit, upgrade, commit, or rollback.
    For the hot patch installation, this parameter can be set to upgradeAutoCommit or rollback.
    **Constraints**:
    N/A
    **Range**:
    - upgradeAutoCommit：upgrade auto-commit
    - upgrade：rolling upgrade
    - commit：upgrade commit
    - rollback：upgrade rollback
    
    **Default Value**:
      N/A
  --upgrade_az
    optional    string    body    **Definition**:
    AZ to be upgraded in a gray upgrade. This parameter is mandatory when upgrade action is set to upgrade (rolling upgrade). Multiple AZs can be upgraded at the same time. Use commas (,) to separate AZs. You cannot enter an AZ that does not belong to the instance.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --upgrade_shard_num
    optional    integer    body    **Definition**:
    Number of shards to be upgraded in a gray upgrade for a distributed instance. This parameter is mandatory when upgrade action is set to upgrade (rolling upgrade). The value cannot be greater than the number of shards that have not been upgraded.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss UpgradeInstanceVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss UpgradeInstanceVersion --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "target_version": "string",
    "upgrade_action": "string",
    "upgrade_az": "string",
    "upgrade_shard_num": 0,
    "upgrade_type": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss UpgradeInstanceVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    **Definition**:
    Job ID. This parameter is returned only when your instance is billed at a pay-per-use basis.
    **Range**:
    N/A
  order_id
    string    **Definition**:
    Order ID. This parameter is returned only when your instance is billed at a yearly/monthly basis.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "2b414788a6004883a02390e2eb0ea227"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
