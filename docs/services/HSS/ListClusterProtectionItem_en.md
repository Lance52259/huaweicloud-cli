# ListClusterProtectionItem

This API is used to obtain all the protection items of a cluster.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/cluster-protect/protection-item`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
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
hcloud HSS ListClusterProtectionItem --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  vuls.[N]
    array<string>    VUL id
  baselines.[N].baseline_desc
    string    Check item description
  baselines.[N].baseline_index
    string    Check item ID
  baselines.[N].baseline_type
    string    Check item type
  malwares.[N].malware_type
    string    Malicious file type.
  images.[N].image_name
    string    Image name
  images.[N].image_version
    string    Image version
  images.[N].id
    string    ID
  clusters.[N].cluster_id
    string    Cluster ID
  clusters.[N].cluster_name
    string    Cluster name
  clusters.[N].cluster_ns.[N]
    array<string>    Namespaces
  clusters.[N].cluster_labels.[N]
    array<string>    Tag name
  clusters.[N].cluster_type
    string    **Definition**
    Cluster type.
    **Range**
    - **k8s**: native Kubernetes cluster
    - **cce**: CCE cluster
    - **ali**: Alibaba Cloud cluster
    - **tencent**: Tencent Cloud cluster
    - **azure**: Microsoft Azure Cloud cluster
    - **aws**: AWS Cloud cluster
    - **self_built_hw**: customer-built cluster on Huawei Cloud
    - **self_built_idc**: IDC on-premises cluster
  clusters.[N].protect_status
    string    **Definition**
    Cluster Protection Status
    **Range**
    - **unprotected**: not protected
    - **plugin error**
    - **protected with policy**: protected by a policy
    - **deploy policy failed**: Policy deployment failed.
    - protected without policy: not protected by any policies
    - **uninstall failed**: Uninstallation failed.
    - **uninstall**
    - **installing**: Installation is in progress.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "baselines": [
    {
      "baseline_desc": "Rule: Restrict the access permission on **/etc/ssh/sshd_config**.",
      "baseline_index": "1.1",
      "baseline_type": "SSH"
    },
    {
      "baseline_desc": "Rule: Use the Ciphers algorithm, which is more secure.",
      "baseline_index": "1.10",
      "baseline_type": "SSH"
    }
  ],
  "clusters": [
    {
      "cluster_id": "08e932a3-a7f0-4d60-ae45-09a629eb3be7",
      "cluster_name": "test-617-rrrrrrrr",
      "protect_status": "unprotected"
    },
    {
      "cluster_id": "441e4d05-7f90-11ee-b311-0255ac1001b2",
      "cluster_name": "ops-show-cluster-1110",
      "cluster_ns": [
        "default",
        "cgs-provider",
        "monitoring",
        "test-dasd",
        "hss",
        "ljx-test"
      ],
      "protect_status": "unprotected"
    },
    {
      "cluster_id": "ba732ee6-3067-11ef-8743-0255ac1001b4",
      "cluster_name": "liuzhaoling-tarenwudong",
      "cluster_ns": [
        "default",
        "hss"
      ],
      "protect_status": "unprotected"
    },
    {
      "cluster_id": "a24b6cb6-3469-11ef-846b-0255ac100b03",
      "cluster_name": "cce-lxl-0627-2",
      "protect_status": "unprotected"
    }
  ],
  "images": [
    {
      "id": "43170",
      "image_name": "anp-agent",
      "image_version": "0.0.2"
    },
    {
      "id": "17518",
      "image_name": "webshell-ljx",
      "image_version": "v1"
    }
  ],
  "malwares": [
    {
      "malware_type": "malwares"
    }
  ],
  "total_num": 2817,
  "vuls": [
    "CVE-2002-2443",
    "CVE-2005-1849",
    "CVE-2009-5155",
    "CVE-2011-2895",
    "CVE-2011-5325",
    "CVE-2012-3425",
    "CVE-2012-5630"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
