# ListCnInfosBeforeReduce

This API is used to query CNs.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/coordinators`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
```

## Examples

```bash
hcloud GaussDBforopenGauss ListCnInfosBeforeReduce --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  max_reduction_num
    integer    **Definition**:
    Maximum number of nodes that can be deleted at a time.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  nodes.[N].id
    string    **Definition**:
    Node ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  nodes.[N].name
    string    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  nodes.[N].status
    string    **Definition**:
    Node status.
    **Constraints**:
    N/A
    **Range**:
    normal: The node is normal.  abnormal: The node is abnormal.  creating: The node is being created.  createfail: The node fails to be created.
    **Default Value**:
    N/A
  nodes.[N].availability_zone
    string    **Definition**:
    AZ.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  nodes.[N].support_reduce
    boolean    **Definition**:
    Whether the node can be deleted.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_id": "cc6fd964d93f4003851dfc29d57d30a5in14",
  "max_reduction_num": 10,
  "nodes": [
    {
      "availability_zone": "az2",
      "id": "25b7f16ee4084b7884d52f1bdfab4e68no14",
      "name": "UTS-gauss-7362_gaussdbv5cn_0",
      "status": "normal",
      "support_reduce": true
    },
    {
      "availability_zone": "az3",
      "id": "ad6f02f31744422fa8ce487e81c9e7afno14",
      "name": "UTS-gauss-7362_gaussdbv5cn_1",
      "status": "normal",
      "support_reduce": true
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
