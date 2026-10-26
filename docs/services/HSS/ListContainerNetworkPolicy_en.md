# ListContainerNetworkPolicy

This API is used to query the list of container cluster network policies.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/container-network/{{cluster_id}}/policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --keyword
    optional    string    query    Keywords
  --namespace
    optional    string    query    Namespaces
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListContainerNetworkPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListContainerNetworkPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "keyword": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListContainerNetworkPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  data_list.[N].policy_id
    string    Policy ID.
  data_list.[N].name
    string    Policy Name
  data_list.[N].namespace
    string    Namespaces
  data_list.[N].policy_content
    object    Network policy content
  data_list.[N].create_time
    string    Created At
  data_list.[N].deploy_status
    boolean    **Definition**
    Whether a policy is successfully delivered to CCE.
    **Range**
    - **true**: successful
    - **false**: failed
  last_update_time
    integer    Latest data synchronization time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "create_time": 1738342860000,
      "deploy_status": true,
      "name": "test",
      "namespace": "default",
      "policy_content": {
        "apiVersion": "networking.k8s.io/v1",
        "kind": "NetworkPolicy",
        "metadata": {
          "creationTimestamp": "2025-09-22T11:55:08Z",
          "generation": 1,
          "managedFields": [
            {
              "apiVersion": "networking.k8s.io/v1",
              "fieldsType": "FieldsV1",
              "fieldsV1": {
                "f:spec": {
                  "f:ingress": {},
                  "f:podSelector": {},
                  "f:policyTypes": {}
                }
              },
              "manager": "cfe-apiserver",
              "operation": "Update",
              "time": "2025-09-22T11:55:08Z"
            }
          ],
          "name": "test",
          "namespace": "default",
          "resourceVersion": "10592549",
          "uid": "af6b040e-0bb4-4456-8841-e3f032d9de69"
        },
        "spec": {
          "ingress": [
            {
              "from": [
                {
                  "namespaceSelector": {
                    "matchLabels": {
                      "project": "hss"
                    }
                  },
                  "podSelector": {}
                }
              ],
              "ports": [
                {
                  "port": 220,
                  "protocol": "TCP"
                }
              ]
            }
          ],
          "podSelector": {
            "matchLabels": {
              "app": "nginx01",
              "version": "v1"
            }
          },
          "policyTypes": [
            "Ingress"
          ]
        }
      },
      "policy_id": "af6b040e-0bb4-4456-8841-e3f032d9de69"
    }
  ],
  "last_update_time": 1757901008750,
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
