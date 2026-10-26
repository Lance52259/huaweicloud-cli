# BatchCheckResults

This API is used to query the pre-check results of tasks in batches.

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/batch-precheck-result`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --jobs.[N]
    required    array<string>    body    Request for querying pre-check results in batches.
    The value cannot be empty. The values must comply with the UUID format. The task ID must be unique.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS BatchCheckResults/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS BatchCheckResults/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "jobs": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS BatchCheckResults/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].precheck_id
    string    Pre-check ID.
  results.[N].result
    boolean    Whether the pre-check items are passed. true: indicates that the pre-check is passed. The task can be started only after the pre-check is passed.
  results.[N].process
    string    Pre-check progress, in percentage.
  results.[N].total_passed_rate
    string    Percentage of passed pre-checks.
  results.[N].rds_instance_id
    string    ID of an RDS DB instance.
  results.[N].job_direction
    string    Migration direction.
    - up: In the cloud DR scenario, the local cloud is the standby cloud.
    - down: In the cloud DR scenario, the local cloud is the primary cloud.
    - non-dbs: self-built
  results.[N].precheck_result.[N].item
    string    Check item.
  results.[N].precheck_result.[N].result
    string    Check results.
  results.[N].precheck_result.[N].failed_reason
    string    Failure cause.
  results.[N].precheck_result.[N].data
    string    Encrypted data.
  results.[N].precheck_result.[N].raw_error_msg
    string    Row error message.
  results.[N].precheck_result.[N].group
    string    Check item group.
  results.[N].precheck_result.[N].failed_sub_jobs.[N].id
    string    ID of the subtask that fails to pass the pre-check.
  results.[N].precheck_result.[N].failed_sub_jobs.[N].name
    string    The name of the subtask that fails to pass the pre-check.
  results.[N].precheck_result.[N].failed_sub_jobs.[N].check_result
    string    Check results.
  results.[N].error_msg
    string    Error message.
  results.[N].error_code
    string    Task error code.
  count
    integer    Total records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "results": [
    {
      "job_direction": "up",
      "precheck_id": "140b5236-88ad-43c8-811c-1268453jb101",
      "precheck_result": [
        {
          "data": "{\"diskSizeTimes\":\"1.5\",\"dstVolumeSize\":\"37660000000\",\"srcIndexSize\":0,\"size\":\"0\",\"srcIndexAmount\":0}",
          "group": "db_disk_size",
          "item": "dstDbDiskSize",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "checkIncreSrcDbExistedInDstDb",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "dbCharacterSetConsistency",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "dbClockConsistency",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "dbCollationServerConsistency",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "dbIsolationLevelConsistency",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "dbParamConsistency",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "dbServerUuidConsistency",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "dstMaxAllowedPacketCheck",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "hasForeignKeyOnUnselectedTable",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "innodbStrictModeConsistency",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "isUserRequireSslLink",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "sqlModeConsistency",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "sqlModeNoEngine",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcBinlogFormatCheck",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcBinlogRowImageCheck",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcDbBinlogExpireLogsDays",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcDbBinlogIsOff",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcDbExistUnsupportEngineTable",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcDbIndexKeyLength",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcDbNameContainsUnsupportedSymbols",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcDbServerIdCheck",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcDstTableNameCaseSensitiveCheck",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcHasNoPkTableWhenTgtHasInvisiblePk",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcRoutinesWithoutPrivilegeCheck",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcTableNameContainsNonAscii",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcTriggerAndEventCheck",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srcViewNameContainsNonAscii",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "srclogSlaveUpdatesCheck",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "userRequirementIsEnoughForDefiner",
          "result": "PASSED"
        },
        {
          "group": "db_params",
          "item": "userSelectObjectsCheck",
          "result": "PASSED"
        },
        {
          "data": "",
          "failed_reason": "",
          "group": "db_target_status",
          "item": "dstStatusCheck",
          "result": "PASSED"
        },
        {
          "group": "db_user_privilege",
          "item": "dstDbPrivilegesIsEnough",
          "result": "PASSED"
        },
        {
          "group": "db_user_privilege",
          "item": "srcDbPrivilegesIsEnoughForIncre",
          "result": "PASSED"
        },
        {
          "group": "db_version",
          "item": "dbVersionMeetRequirement",
          "result": "PASSED"
        },
        {
          "group": "db_version",
          "item": "dstDbVersionSupport",
          "result": "PASSED"
        },
        {
          "group": "db_version",
          "item": "srcDbVersionSupport",
          "result": "PASSED"
        },
        {
          "group": "network",
          "item": "dstDbConnection",
          "result": "PASSED"
        },
        {
          "group": "network",
          "item": "srcDbConnection",
          "result": "PASSED"
        }
      ],
      "process": "100%",
      "rds_instance_id": "e05a3679efe241d8b5dee80b17c1a863in01",
      "result": true,
      "total_passed_rate": "100%"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
