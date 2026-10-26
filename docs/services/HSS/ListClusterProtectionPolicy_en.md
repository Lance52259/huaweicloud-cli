# ListClusterProtectionPolicy

This API is used to obtain the cluster protection policies.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/cluster-protect/policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
  --cluster_id
    optional    string    query    Specifies the cluster ID.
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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListClusterProtectionPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListClusterProtectionPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListClusterProtectionPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    Minimum value: 0; maximum value: 10,000
  x_auth_token
    string    **Definition**
    User token.
    **Range**
    The value can contain 1 to 32,768 characters.
  project_id
    string    **Definition**
    Project ID.
    **Range**
    The value can contain 1 to 32,768 characters.
  enterprise_project_id
    string    **Definition**
    ID of the enterprise project that the server belongs to.
    **Range**
    The value can contain 1 to 256 characters.
  region
    string    **Definition**
    Region ID
    **Range**
    The value can contain 1 to 32,768 characters.
  general_policy_num
    integer    **Definition**
    Number of common policies.
    **Range**
    The value range is 0 to 2,147,483,647.
  malicious_image_policy_num
    integer    **Definition**
    Number of malicious image policies.
    **Range**
    The value range is 0 to 2,147,483,647.
  security_policy_num
    integer    **Definition**
    Number of secure image policies.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].cluster_id
    string    **Definition**
    Cluster ID.
    **Range**
    N/A
  data_list.[N].cluster_name
    string    **Definition**
    Cluster name.
    **Range**
    N/A
  data_list.[N].content
    object    **Definition**
    Policy content.
    **Range**
    N/A
  data_list.[N].deploy_content
    string    **Definition**
    Deployment content.
    **Range**
    N/A
  data_list.[N].parameters
    string    **Definition**
    Parameter.
    **Range**
    N/A
  data_list.[N].policy_name
    string    **Definition**
    Policy name.
    **Range**
    N/A
  data_list.[N].policy_id
    string    **Definition**
    Policy ID.
    **Range**
    N/A
  data_list.[N].resources.[N].cluster_id
    string    **Definition**
    Cluster ID.
    **Range**
    N/A
  data_list.[N].resources.[N].cluster_name
    string    **Definition**
    Cluster name.
    **Range**
    N/A
  data_list.[N].resources.[N].images.[N]
    array<string>    **Definition**
    Image
    **Range**
    N/A
  data_list.[N].resources.[N].labels.[N]
    array<string>    **Definition**
    Tag
    **Range**
    N/A
  data_list.[N].resources.[N].namespace
    string    **Definition**
    Namespace.
    **Range**
    N/A
  data_list.[N].template_id
    string    **Definition**
    Template ID.
    **Range**
    N/A
  data_list.[N].template_name
    string    **Definition**
    Template name.
    **Range**
    N/A
  data_list.[N].template_type
    string    **Definition**
    Template type.
    **Range**
    N/A
  data_list.[N].description
    string    **Definition**
    Description.
    **Range**
    N/A
  data_list.[N].update_time
    integer    **Definition**
    Update time.
    **Range**
    N/A
  data_list.[N].create_time
    integer    **Definition**
    Creation time.
    **Range**
    N/A
  data_list.[N].image_num
    integer    **Definition**
    Number of protected images.
    **Range**
    N/A
  data_list.[N].labels_num
    integer    **Definition**
    Number of protection labels.
    **Range**
    N/A
  data_list.[N].status
    string    **Definition**
    Status.
    **Range**
    N/A
  data_list.[N].white_images.[N].cluster_id
    string    **Definition**
    Cluster ID.
    **Range**
    N/A
  data_list.[N].white_images.[N].image_name
    string    **Definition**
    Image name.
    **Range**
    N/A
  data_list.[N].white_images.[N].image_version
    string    **Definition**
    Image tag.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "cluster_id": "a4fda1ec-8af2-11f1-b224-0255ac100b0f",
      "cluster_name": "buyaodong-rasptest-0729",
      "content": {
        "action": 1,
        "enable_image_startup": false,
        "policy_type": "vuls",
        "risky_item": [],
        "severity": 7
      },
      "deploy_content": "{\"apiVersion\":\"constraints.gatekeeper.sh/v1beta1\",\"kind\":\"K8sMaliciousImagePrevent\",\"metadata\":{\"name\":\"k8smaliciousimageprevent-c0a9c9\"},\"spec\":{\"enforcementAction\":\"deny\",\"match\":{\"kinds\":[{\"apiGroups\":[\"apps\"],\"kinds\":[\"Deployment\"]},{\"apiGroups\":[\"\"],\"kinds\":[\"Pod\"]}],\"namespaceSelector\":{\"matchExpressions\":[{\"key\":\"kubernetes.io/metadata.name\",\"operator\":\"In\",\"values\":[\"default\"]}]}},\"parameters\":{\"images\":[\"tomcat_rasp:vulns\",\"tomcat_rasp:8-1.4.1\",\"tomcat_rasp:9-1.4.1\"],\"labels\":[],\"policyType\":\"vuls\",\"riskyItem\":[],\"severity\":7,\"unscanned\":\"false\"}}}",
      "description": "K8sMaliciousImagePrevent20260806154148559",
      "image_num": 3,
      "labels_num": 0,
      "policy_id": "fe57ef4b-69db-41f8-9e25-881a8ac0a9c9",
      "policy_name": "K8sMaliciousImagePrevent20260806154148559",
      "resources": [
        {
          "cluster_id": "a4fda1ec-8af2-11f1-b224-0255ac100b0f",
          "cluster_name": "buyaodong-rasptest-0729",
          "images": [
            "tomcat_rasp:vulns",
            "tomcat_rasp:8-1.4.1",
            "tomcat_rasp:9-1.4.1"
          ],
          "labels": [],
          "namespace": "default"
        }
      ],
      "status": "inuse",
      "template_id": "f88c312e-17dc-4940-8887-b430092defau",
      "template_name": "K8sMaliciousImagePrevent",
      "template_type": "maliciousImage",
      "white_images": [
        {
          "image_name": "nginx",
          "image_version": "v1"
        }
      ]
    }
  ],
  "enterprise_project_id": "0",
  "general_policy_num": 0,
  "malicious_image_policy_num": 1,
  "project_id": "",
  "security_policy_num": 0,
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
