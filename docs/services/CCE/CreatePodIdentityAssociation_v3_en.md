# CreatePodIdentityAssociation

This API is used to create pod-identity association，In which service account in certain cluster is bound to agency

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/pod-identity-associations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --agencyName
    required    string    body    **Definition**: 
    Name of the agency assigned to the pod-identity association. It can be a general agency or a trust agency
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  --namespace
    required    string    body    **Definition**: 
    The namespace to which the serviceaccount of the pod-identity association belongs
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  --serviceAccount
    required    string    body    **Definition**: 
    Serviceaccount name of the pod-identity association
    **Constraints**: 
    A single serviceaccount can be related to one pod-identity association at most
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  --tags.[N].key
    optional    string    body    **Details**: 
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
  --tags.[N].value
    optional    string    body    Value.
    - Can be null but not the default. Max characters: 255.
    - Use letters, digits, and spaces in UTF-8 format.
    - Can contain the following special characters: **_.:/=+-@**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE CreatePodIdentityAssociation/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE CreatePodIdentityAssociation/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agencyName": "string",
    "namespace": "string",
    "serviceAccount": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE CreatePodIdentityAssociation/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  uid
    string    **Definition**: 
    UID of the pod-identity association
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  clusterId
    string    **Definition**: 
    The cluster ID to which the pod-identity association belongs
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  namespace
    string    **Definition**: 
    The namespace to which the serviceaccount of the pod-identity association belongs
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  serviceAccount
    string    **Definition**: 
    Serviceaccount name of the pod-identity association
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  agencyName
    string    **Definition**: 
    Name of the agency assigned to the pod-identity association. It can be a general agency or a trust agency
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  tags.[N].key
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
  tags.[N].value
    string    Value.
    - Can be null but not the default. Max characters: 255.
    - Use letters, digits, and spaces in UTF-8 format.
    - Can contain the following special characters: **_.:/=+-@**.
  createdAt
    string    **Definition**: 
    Creation time of the pod-identity association
    **Constraints**: 
    N/A 
    **Range**: 
    N/A 
    **Default Value**: 
    N/A
  modifiedAt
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

### Successful response example (HTTP 201)

```json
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
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
