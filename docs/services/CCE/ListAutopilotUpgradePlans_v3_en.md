# ListAutopilotUpgradePlans

This API is used to obtain an automatic cluster upgrade plan.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/upgradeplans`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
```

## Examples

```bash
hcloud CCE ListAutopilotUpgradePlans/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  kind
    string    API type. The value is fixed at **List** and cannot be changed.
  apiVersion
    string    API version. The value is fixed at **v3** and cannot be changed.
  items.kind
    string    API type. The value is fixed at **UpgradePlan** and cannot be changed.
  items.apiVersion
    string    API version. The value is fixed at **v3** and cannot be changed.
  items.metadata.uid
    string    **Definition** 
    Unique ID 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  items.metadata.name
    string    **Definition** 
    Resource name 
    **Constraints**
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  items.metadata.labels.{*}
    string    **Definition** 
    Resource labels in key-value pairs. This is a reserved field. Inputting values will not work. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  items.metadata.annotations.{*}
    string    **Definition** 
    Resource annotations in the format of key-value pairs 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  items.metadata.updateTimestamp
    string    **Definition** 
    Update time 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  items.metadata.creationTimestamp
    string    **Definition** 
    Creation time 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  items.spec.clusterID
    string    Cluster ID
  items.spec.clusterVersion
    string    Current cluster version
  items.spec.targetVersion
    string    Target cluster version
  items.spec.notBefore
    string    The earliest time for executing an automatic upgrade plan (UTC time). It must be earlier than the time specified for **notBeforeDeadline**.
  items.spec.notAfter
    string    The latest time for executing an automatic upgrade plan (UTC time)
  items.spec.notBeforeDeadline
    string    The latest time to start an automatic upgrade plan (UTC time)
  items.status.phase
    string    Status of an automatic upgrade plan
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v3",
  "items": [
    {
      "apiVersion": "v3",
      "kind": "UpgradePlan",
      "metadata": {
        "uid": "5ddfddfe-87db-11ec-b5e5-0255ac111914"
      },
      "spec": {
        "clusterID": "b4b9e60f-8aa2-11ee-af09-0255ac10004f",
        "currentVersion": "v1.27.6-r0",
        "notAfter": "2025-01-06 20:00:00 +0000 UTC",
        "notBefore": "2025-01-06 16:00:00 +0000 UTC",
        "notBeforeDeadline": "2025-01-30 20:00:00 +0000 UTC",
        "targetVersion": "v1.27.9-r0"
      },
      "status": {
        "phase": "Pending"
      }
    }
  ],
  "kind": "List"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
