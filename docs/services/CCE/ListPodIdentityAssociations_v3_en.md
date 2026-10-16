# ListPodIdentityAssociations

The API is used to obtain the pod-identity association list in certain cluster

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/pod-identity-associations`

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
hcloud CCE ListPodIdentityAssociations/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].uid
    string    **Definition**: 
    UID of the pod-identity association
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  [N].clusterId
    string    **Definition**: 
    The cluster ID to which the pod-identity association belongs
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  [N].namespace
    string    **Definition**: 
    The namespace to which the serviceaccount of the pod-identity association belongs
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  [N].serviceAccount
    string    **Definition**: 
    Serviceaccount name of the pod-identity association
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  [N].agencyName
    string    **Definition**: 
    Name of the agency assigned to the pod-identity association. It can be a general agency or a trust agency
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  [N].tags.[N].key
    string    **Details**: 
    Key 
    **Constraints**: 
    None 
    **Options**: 
    - The value cannot be empty and cannot start or end with spaces. A maximum of 128 characters is supported. 
    - The value can contain letters, digits, and spaces in UTF-8 format. 
    - The value can contain the following special characters: _.:=+-@ 
    - The value cannot start with **\_sys\_**. 
    
    **Default value**: 
    N/A
  [N].tags.[N].value
    string    Value.
    - Can be null but not the default. Max characters: 255.
    - Use letters, digits, and spaces in UTF-8 format.
    - Can contain the following special characters: **_.:/=+-@**.
  [N].createdAt
    string    **Definition**: 
    Creation time of the pod-identity association
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  [N].modifiedAt
    string    **Definition**: 
    Last update time of the pod-identity association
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
[
  {
    "agencyName": "example-agency",
    "clusterId": "402358e8-2e3a-4531-bae7-fe9cbxxxxxx1",
    "createdAt": "",
    "modifiedAt": "",
    "namespace": "example-namespace",
    "serviceAccount": "example-serviceaccount",
    "tags": [
      {
        "key": "example-tag-key",
        "value": "example-tag-val"
      }
    ],
    "uid": "402358e8-2e3a-4531-bae7-fe9cbxxxxxx1"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
