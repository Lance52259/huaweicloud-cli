# ListAddonTemplates

This API is used to obtain the add-on template list.

- Service: UCS (UCS)
- API Version: v1
- Request: `GET /v1/addontemplates`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --addon_template_name
    optional    string    query    Add-on template name
  --base_update_addon_version
    optional    string    query    Earliest add-on version
  --cluster_id
    optional    string    query    Cluster ID
  --newest
    optional    string    query    Whether to obtain the latest status of the add-on created in the cluster
  --version
    optional    string    query    Add-on package version
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UCS ListAddonTemplates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS ListAddonTemplates --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "addon_template_name": "value",
    "base_update_addon_version": "value",
    "cluster_id": "value",
    "newest": "value",
    "version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UCS ListAddonTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  kind
    string    API type
  apiVersion
    string    API version
  items.[N].kind
    string    API type
  items.[N].apiVersion
    string    API version
  items.[N].metadata.uid
    string    UID
  items.[N].metadata.name
    string    Object name
  items.[N].metadata.labels.{*}
    string    Object label
  items.[N].metadata.annotations.{*}
    string    Object annotation
  items.[N].metadata.creationTimestamp
    string    Creation time
  items.[N].metadata.updateTimestamp
    string    Update time
  items.[N].spec.type
    string    Add-on installation type. The value can be **helm** or **static**.
  items.[N].spec.require
    boolean    Whether the add-on is mandatory
  items.[N].spec.labels.[N]
    array<string>    Add-on label list
  items.[N].spec.logoURL
    string    Logo URL
  items.[N].spec.readmeURL
    string    README URL
  items.[N].spec.description
    string    Description
  items.[N].spec.versions.[N].id
    string    Add-on package version ID
  items.[N].spec.versions.[N].version
    string    Add-on version
  items.[N].spec.versions.[N].input.{*}
    object    Input
  items.[N].spec.versions.[N].stable
    boolean    Whether the add-on version is a stable release
  items.[N].spec.versions.[N].translate.{*}
    object    Translation information used by the GUI
  items.[N].spec.versions.[N].supportVersions.[N].category
    string    Supported cluster types
  items.[N].spec.versions.[N].supportVersions.[N].clusterType
    string    Supported cluster types (such as **BareMetal**, **VirtualMachine**, and **Windows**)
  items.[N].spec.versions.[N].supportVersions.[N].clusterVersion.[N]
    array<string>    Supported cluster versions (regular expressions are supported, for example, .* matches all cluster versions)
  items.[N].spec.versions.[N].creationTimestamp
    string    Record creation time
  items.[N].spec.versions.[N].updateTimestamp
    string    Record update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v3",
  "items": [
    {
      "apiVersion": "v3",
      "kind": "Addon",
      "metadata": {
        "creationTimestamp": "2021-06-07T03:08:19Z",
        "name": "swr-kritis",
        "uid": "swr-kritis",
        "updateTimestamp": "2021-07-22T06:12:30Z"
      },
      "spec": {
        "description": "A component",
        "labels": [
          "Maintenance"
        ],
        "type": "helm",
        "versions": [
          {
            "creationTimestamp": "2021-06-08T14:02:02Z",
            "input": {
              "basic": {
                "image_version": "1.0.1",
                "platform": "linux-amd64",
                "swr_addr": "100.79.1.215:20202",
                "swr_user": "hwofficial"
              },
              "parameters": {
                "custom": {
                  "kms": {
                    "key_id": "291bb3b7-c57f-45fb-8690-66f68a06de58,291bb3b7-c57f-45fb-8690-66f68a06de58"
                  },
                  "verify_images": "niuwz2-asm4a4-cer.swr.myhuaweicloud.com/test/*:*,niuwz2-asm4a4-cer.swr.myhuaweicloud.com/test2/*:*"
                },
                "flavor1": {
                  "description": "Has only one instance",
                  "name": "Single",
                  "replicas": 1,
                  "resources": [
                    {
                      "limitsCpu": "2000m",
                      "limitsMem": "256Mi",
                      "name": "swr-kritis",
                      "requestsCpu": "200m",
                      "requestsMem": "64Mi"
                    }
                  ]
                }
              }
            },
            "stable": true,
            "supportVersions": [
              {
                "clusterType": "VirtualMachine",
                "clusterVersion": [
                  "v1.(15|17|19).*"
                ]
              },
              {
                "clusterType": "ARM64",
                "clusterVersion": [
                  "v1.(15).*"
                ]
              }
            ],
            "translate": {
              "en_US": {
                "addon": {
                  "changeLog": "add kritis",
                  "description": "kritis plugin, signature"
                },
                "description": {
                  "Parameters.custom.kms.keyid": "kms of key id, 291bb3b7-c57f-45fb-8690-66f68a06de58,391aa321-az72-3fab-4680-12f58c1645g6",
                  "Parameters.custom.verifyimages": "verify signature of the blacklist, test-asm4a4-cer.swr.myhuaweicloud.com/test/*:*,test-asm4a4-cer.swr.myhuaweicloud.com/test2/*:*"
                }
              },
              "zh_CN": {
                "addon": {
                  "changeLog": "Added kritis",
                  "description": "kritis add-on for signature verification"
                },
                "description": {
                  "Parameters.custom.kms.keyid.d": "Key ID of the KMS signature. The format is 291bb3b7-c57f-45fb-8690-66f68a06de58,391aa321-az72-3fab-4680-12f58c1645g6.",
                  "Parameters.custom.verifyimages": "Blocklist that requires signature verification. The format is test-asm4a4-cer.swr.myhuaweicloud.com/test/*:*,test-asm4a4-cer.swr.myhuaweicloud.com/test2/*:*."
                }
              }
            },
            "updateTimestamp": "2021-06-09T12:29:07Z",
            "version": "1.0.1"
          }
        ]
      }
    }
  ],
  "kind": "Addon"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
