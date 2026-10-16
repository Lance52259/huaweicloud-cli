# DebugCaseSync

Debugging a Case

- Service: CPTS (CPTS)
- API Version: v1
- Request: `POST /v2/{{project_id}}/test-suites/{{test_suite_id}}/cases/{{case_id}}/debug`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --case_id
    required    string    path    Case ID.
  --test_suite_id
    required    integer    path    Test project ID.
  --cluster_id
    required    integer    body    Resource group ID.
  --cluster_type
    required    string    body    Resource group type (**shared-cluster-internet**: shared resource group; **private-cluster**: private resource group).
  --status
    required    integer    body    Status (**9**: debugging started).
  --type
    required    integer    body    Task type. The value is fixed to **1**.
  --without_package
    required    integer    body    Whether to use the pay-per-use billing mode when the VUM of the package is insufficient. The value is fixed at **0** in the current edition.
```

## Examples

1. Run `hcloud CPTS DebugCaseSync --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS DebugCaseSync --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "cluster_id": 1,
    "cluster_type": "value",
    "status": 1,
    "type": 1,
    "without_package": 1
  },
  "path": {
    "case_id": "value",
    "project_id": "value",
    "test_suite_id": 1
  }
}
```

```bash
hcloud CPTS DebugCaseSync --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Status code.
  extend
    string    Extension information.
  message
    string    Description.
  result
    string    Result.
  result.author
    string    Initiator of a debugging task.
  result.cases
    array    Case information of a debugging task.
  result.createTime
    string    Time when a debugging task is created.
  result.errorInfo
    string    Error message about a debugging task.
  result.groupName
    string    Test resource group to which a debugging task belongs.
  result.projectId
    string    ID of the project to which a debugging task belongs.
  result.region
    string    Region to which a debugging task belongs.
  result.requestData
    string    Delivered data of a debugging task.
  result.scriptType
    string    Script type of a debugging task.
  result.state
    string    Status of a debugging task.
  result.taskId
    string    Debugging task ID.
  result.taskName
    string    Debugging task name.
  result.taskType
    string    Debugging task type.
  result.testSuiteId
    string    Project ID of a debugging task.
  result.updateTime
    string    Time when a debugging task is updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "extend": null,
  "message": "success",
  "result": {
    "author": "52b5a18ae29f4d548241a4a248b91ed1",
    "cases": [
      {}
    ],
    "createTime": "2023-11-14T11:25:34.868+00:00",
    "errorInfo": null,
    "groupName": 0,
    "projectId": "545b13e441bd4b879dbd4778f18a5f34",
    "region": "roma-dev-2-x86",
    "requestData": {
      "bodyFileLinks": [],
      "case_id": "45793",
      "domainId": "f15f785682b84e0ead429a6b3c7523d4",
      "domain_bind_rel": [
        {
          "domain": "www.baidu.com",
          "ips": [
            "71.160.79.104"
          ]
        }
      ],
      "enable_full_link": false,
      "pluginPath": "https://perftest-bucket.obsv3.roma-dev-2-x86.romadev2x86.ext.domain-example.com:443/roma-dev-2-x86/cpts-build/f15f785682b84e0ead429a6b3c7523d4/43037/0/case_45793_35ebdcbc3e2a08c200db0bf75b2964c38aac9f4a2ef018af98edb8101c92ea4c.so?AWSAccessKeyId=AJIRTGGBKOHWZAHTLZHA\u0026Expires=1700565934\u0026Signature=nqBIWmneyZ74HwTVaLzJ3efIHUE%3D",
      "regionId": "roma-dev-2-x86",
      "vars": []
    },
    "scriptType": "GO",
    "state": "NEW",
    "taskId": "4ecd2fe2399a4f75b6f08ad5fce0ce2f",
    "taskName": "Create a case named **1699961134**.",
    "taskType": "CPTS",
    "testSuiteId": 43037,
    "updateTime": "2023-11-14T11:25:34.868+00:00"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
