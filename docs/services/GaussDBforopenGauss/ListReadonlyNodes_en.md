# ListReadonlyNodes

This API is used to query the read replicas of an instance and the maximum number of read replicas supported by the instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/readonly-nodes`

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
hcloud GaussDBforopenGauss ListReadonlyNodes --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  nodes.[N].id
    string    **Definition**:
    Node ID.
    **Range**:
    N/A
  nodes.[N].name
    string    **Definition**:
    Node name.
    **Range**:
    N/A
  nodes.[N].status
    string    **Definition**:
    Node status.
    **Range**:
     - normal：A node is available.
     - abnormal：A node is abnormal.
     - creating：A node is being created.
     - createfail：A node failed to be created.
  nodes.[N].availability_zone
    string    **Definition**:
    AZ that the node belongs to.
    **Range**:
    N/A
  max_readonly_node_num
    integer    **Definition**:
    Maximum number of read replicas that can be added to an instance.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "max_readonly_node_num": 3,
  "nodes": [
    {
      "id": "b36d146eb751424dbeecacdcb3287732no14",
      "name": "hwc-test -0000_root_3",
      "normal": " az2xahz",
      "status": "normal"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
