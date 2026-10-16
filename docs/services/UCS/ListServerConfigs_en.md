# ListServerConfigs

This API is used to obtain the global configuration of each cluster type.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/serverconfig`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud UCS ListServerConfigs --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  onpremises.versionsInfo.[N].kubernetesVersion
    string    Kubernetes cluster version
  onpremises.versionsInfo.[N].releaseVersion
    string    Release version
  onpremises.versionsInfo.[N].ucsctlDownloadURL
    string    URL for downloading ucs-ctl
  onpremises.versionsInfo.[N].arch
    string    Compatible CPU architecture
  onpremises.versionsInfo.[N].obsEndpoint
    string    OBS endpoint
  onpremises.versionsInfo.[N].packagePath
    string    Software package storage path
  onpremises.versionsInfo.[N].imagesPackagePath
    string    Image package storage path
  onpremises.versionsInfo.[N].targetVersion
    string    Target version
  federations.versionsInfo.[N].currentVersion.FederationVersion
    string    Federation version
  federations.versionsInfo.[N].targetVersions.[N].FederationVersion
    string    Federation version
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "federations": {
    "versionsInfo": [
      {
        "currentVersion": {
          "FederationVersion": "v1.10.7-r29"
        },
        "targetVersions": [
          {
            "FederationVersion": "v1.10.7-t0813"
          }
        ]
      },
      {
        "currentVersion": {
          "FederationVersion": "v1.10.7-r27"
        },
        "targetVersions": [
          {
            "FederationVersion": "v1.10.7-r28"
          }
        ]
      },
      {
        "currentVersion": {
          "FederationVersion": "v1.10.7-r28"
        },
        "targetVersions": [
          {
            "FederationVersion": "v1.10.7-r29"
          }
        ]
      },
      {
        "currentVersion": {
          "FederationVersion": "1.10.3-r10"
        },
        "targetVersions": [
          {
            "FederationVersion": "v1.10.7-t0928"
          }
        ]
      }
    ]
  },
  "onpremises": {
    "versionsInfo": [
      {
        "arch": "amd64",
        "imagesPackagePath": "packages/ucs-onpremise/25.3.0/ucs-onpremise_images_25.3.0.2_amd64.tar.gz",
        "kubernetesVersion": "1.28.5",
        "obsEndpoint": "https://ucs-onprem.obs.cn-north-5.ulanqab.huawei.com",
        "packagePath": "packages/ucs-onpremise/25.3.0/ucs-onpremise_25.3.0.2_amd64.tar.gz",
        "releaseVersion": "25.3.0",
        "ucsctlDownloadURL": "toolkits/ucs-ctl/ucsadm-25.3.0.2/amd64/ucs-ctl"
      },
      {
        "arch": "arm64",
        "imagesPackagePath": "packages/ucs-onpremise/25.3.0/ucs-onpremise_images_25.3.0.2_arm64.tar.gz",
        "kubernetesVersion": "1.28.5",
        "obsEndpoint": "https://ucs-onprem.obs.cn-north-5.ulanqab.huawei.com",
        "packagePath": "packages/ucs-onpremise/25.3.0/ucs-onpremise_25.3.0.2_arm64.tar.gz",
        "releaseVersion": "25.3.0",
        "ucsctlDownloadURL": "toolkits/ucs-ctl/ucsadm-25.3.0.2/arm64/ucs-ctl"
      }
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
