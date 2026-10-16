# ListClusterProtectionPolicyDetail

This API is used to view details about a specified policy.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/cluster-protect/policy/{{policy_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    **Definition**
    Policy ID.
    **Constraints**
    Mandatory.
    **Range**
    The value can contain 1 to 64 characters.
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
```

## Examples

```bash
hcloud HSS ListClusterProtectionPolicyDetail --cli-profile=profileName --project_id=value --policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
      "cluster_id": "149dab20-2ebb-4925-8ca8-6bfd511a8f01",
      "cluster_name": "test-lby",
      "content": {
        "action": 0,
        "enable_image_startup": false,
        "policy_type": "baselines",
        "risky_item": [
          "1.1",
          "1.10",
          "1.11",
          "1.12",
          "1.13",
          "1.14",
          "1.15",
          "1.16",
          "1.17",
          "1.2",
          "1.3",
          "1.4",
          "1.5",
          "1.6",
          "1.7",
          "1.8",
          "1.9"
        ],
        "severity": 4
      },
      "description": "testK8s",
      "image_num": 10,
      "labels_num": 0,
      "policy_id": "042a0ffd-6883-4ea6-be28-9e20ff83cb10",
      "policy_name": "Default template",
      "resources": [
        {
          "cluster_id": "149dab20-2ebb-4925-8ca8-6bfd511a8f01",
          "cluster_name": "test-lby",
          "images": [
            "anp-agent"
          ],
          "labels": []
        }
      ],
      "status": "inuse",
      "template_id": "",
      "white_images": []
    }
  ],
  "enterprise_project_id": "0",
  "project_id": "84bxxx",
  "total_num": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
