# UpdateAddonInstance

This API is used to update an add-on instance.

- Service: UCS (UCS)
- API Version: v1
- Request: `PUT /v1/addons/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --id
    required    string    path    Add-on instance ID
  --apiVersion
    required    string    body    API version. The value must be **v3**.
  --kind
    required    string    body    API type. The value must be **Addon**.
  --metadata.annotations.{*}
    optional    string    body    Annotation
  --metadata.creationTimestamp
    optional    string    body    Creation time
  --metadata.generateName
    optional    string    body    If no name is provided, the server uses the prefix to generate a unique name.
  --metadata.generation
    optional    string    body    Generation of the desired resource state
  --metadata.labels.{*}
    optional    string    body    Label
  --metadata.managedFields.[N].apiVersion
    optional    string    body    Resource API version used by a manager for defining fields
  --metadata.managedFields.[N].fieldsType
    optional    string    body    Field structure format. The value is fixed at "FieldsV1".
  --metadata.managedFields.[N].fieldsV1
    optional    object    body    Information about the managed fields
  --metadata.managedFields.[N].manager
    optional    string    body    Manager name
  --metadata.managedFields.[N].operation
    optional    string    body    Operation type that causes this entry being created. The value can only be **Apply** or **Update**.
  --metadata.managedFields.[N].time
    optional    string    body    Timestamp when this entry was created or last updated
  --metadata.name
    optional    string    body    Resource name
  --metadata.namespace
    optional    string    body    Namespace
  --metadata.ownerReferences.[N].apiVersion
    optional    string    body    API version of the referent
  --metadata.ownerReferences.[N].blockOwnerDeletion
    optional    boolean    body    If the value is **true** and the owner has a finalizer named **foregroundDeletion**, the owner cannot be deleted until this reference is removed.
  --metadata.ownerReferences.[N].controller
    optional    boolean    body    If the value is **true**, this reference points to the controller that manages the resource.
  --metadata.ownerReferences.[N].kind
    optional    string    body    Type of the referent
  --metadata.ownerReferences.[N].name
    optional    string    body    Name of the referent
  --metadata.ownerReferences.[N].uid
    optional    string    body    UID of the referent
  --metadata.resourceVersion
    optional    string    body    Internal version of a resource
  --metadata.uid
    optional    string    body    Resource ID
  --metadata.updateTimestamp
    optional    string    body    Update time
  --spec.addonTemplateLabels.[N]
    optional    array<string>    body    Add-on template label
  --spec.addonTemplateLogo
    optional    string    body    Add-on template logo
  --spec.addonTemplateName
    optional    string    body    Add-on template name
  --spec.addonTemplateType
    optional    string    body    Add-on template type
  --spec.clusterID
    optional    string    body    Cluster ID
  --spec.description
    optional    string    body    Description
  --spec.namespace
    optional    string    body    Namespace
  --spec.parameters.dry_run
    optional    boolean    body    Whether to simulate only the installation process
  --spec.parameters.include_hooks
    optional    boolean    body    Whether hooks are allowed during the update or deletion
  --spec.parameters.name_template
    optional    string    body    Name template of the resources to be published
  --spec.parameters.no_hooks
    optional    boolean    body    Whether hooks are forbidden
  --spec.parameters.recreate
    optional    boolean    body    Whether to forcibly recreate resources
  --spec.parameters.release_version
    optional    integer    body    Source version for rollback
  --spec.parameters.replace
    optional    boolean    body    Whether to allow the reuse of existing names
  --spec.parameters.reset_values
    optional    boolean    body    Used for resetting **values** during the update
  --spec.values.{*}
    optional    object    body    Add-on instance configuration parameters
  --spec.version
    optional    string    body    Add-on version
  --status.Reason
    optional    string    body    Reason for the change
  --status.currentVersion.creationTimestamp
    optional    string    body    Record creation time
  --status.currentVersion.id
    optional    string    body    Add-on package version ID
  --status.currentVersion.input.{*}
    optional    object    body    Input
  --status.currentVersion.stable
    optional    boolean    body    Whether the add-on version is a stable release
  --status.currentVersion.supportVersions.[N].category
    optional    string    body    Supported cluster types
  --status.currentVersion.supportVersions.[N].clusterType
    optional    string    body    Supported cluster types (such as **BareMetal**, **VirtualMachine**, and **Windows**)
  --status.currentVersion.supportVersions.[N].clusterVersion.[N]
    optional    array<string>    body    Supported cluster versions (regular expressions are supported, for example, .* matches all cluster versions)
  --status.currentVersion.translate.{*}
    optional    object    body    Translation information used by the GUI
  --status.currentVersion.updateTimestamp
    optional    string    body    Record update time
  --status.currentVersion.version
    optional    string    body    Add-on version
  --status.message
    optional    string    body    Change details
  --status.status
    optional    string    body    Status
  --status.targetVersions.[N]
    optional    array<string>    body    Target version
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud UCS UpdateAddonInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud UCS UpdateAddonInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "creationTimestamp": "string",
      "generateName": "string",
      "generation": "string",
      "labels": {
        "{*}": "value"
      },
      "managedFields": [
        {
          "apiVersion": "string",
          "fieldsType": "string",
          "fieldsV1": {},
          "manager": "string",
          "operation": "string",
          "time": "string"
        }
      ],
      "name": "string",
      "namespace": "string",
      "ownerReferences": [
        {
          "apiVersion": "string",
          "blockOwnerDeletion": true,
          "controller": true,
          "kind": "string",
          "name": "string",
          "uid": "string"
        }
      ],
      "resourceVersion": "string",
      "uid": "string",
      "updateTimestamp": "string"
    },
    "spec": {
      "addonTemplateLabels": [
        {}
      ],
      "addonTemplateLogo": "string",
      "addonTemplateName": "string",
      "addonTemplateType": "string",
      "clusterID": "string",
      "description": "string",
      "namespace": "string",
      "parameters": {
        "dry_run": true,
        "include_hooks": true,
        "name_template": "string",
        "no_hooks": true,
        "recreate": true,
        "release_version": 0,
        "replace": true,
        "reset_values": true
      },
      "values": {
        "{*}": "value"
      },
      "version": "string"
    },
    "status": {
      "Reason": "string",
      "currentVersion": {
        "creationTimestamp": "string",
        "id": "string",
        "input": {
          "{*}": "value"
        },
        "stable": true,
        "supportVersions": [
          {
            "category": "string",
            "clusterType": "string",
            "clusterVersion": [
              {}
            ]
          }
        ],
        "translate": {
          "{*}": "value"
        },
        "updateTimestamp": "string",
        "version": "string"
      },
      "message": "string",
      "status": "string",
      "targetVersions": [
        {}
      ]
    }
  },
  "path": {
    "id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud UCS UpdateAddonInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  kind
    string    API type. The value must be **Addon**.
  apiVersion
    string    API version. The value must be **v3**.
  metadata.uid
    string    Resource ID
  metadata.name
    string    Resource name
  metadata.generateName
    string    If no name is provided, the server uses the prefix to generate a unique name.
  metadata.namespace
    string    Namespace
  metadata.labels.{*}
    string    Label
  metadata.annotations.{*}
    string    Annotation
  metadata.creationTimestamp
    string    Creation time
  metadata.updateTimestamp
    string    Update time
  metadata.resourceVersion
    string    Internal version of a resource
  metadata.generation
    string    Generation of the desired resource state
  metadata.managedFields.[N].manager
    string    Manager name
  metadata.managedFields.[N].operation
    string    Operation type that causes this entry being created. The value can only be **Apply** or **Update**.
  metadata.managedFields.[N].apiVersion
    string    Resource API version used by a manager for defining fields
  metadata.managedFields.[N].time
    string    Timestamp when this entry was created or last updated
  metadata.managedFields.[N].fieldsType
    string    Field structure format. The value is fixed at "FieldsV1".
  metadata.managedFields.[N].fieldsV1
    object    Information about the managed fields
  metadata.ownerReferences.[N].apiVersion
    string    API version of the referent
  metadata.ownerReferences.[N].kind
    string    Type of the referent
  metadata.ownerReferences.[N].name
    string    Name of the referent
  metadata.ownerReferences.[N].uid
    string    UID of the referent
  metadata.ownerReferences.[N].controller
    boolean    If the value is **true**, this reference points to the controller that manages the resource.
  metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If the value is **true** and the owner has a finalizer named **foregroundDeletion**, the owner cannot be deleted until this reference is removed.
  spec.clusterID
    string    Cluster ID
  spec.version
    string    Add-on version
  spec.addonTemplateName
    string    Add-on template name
  spec.addonTemplateType
    string    Add-on template type
  spec.addonTemplateLogo
    string    Add-on template logo
  spec.addonTemplateLabels.[N]
    array<string>    Add-on template label
  spec.description
    string    Description
  spec.values.{*}
    object    Add-on instance configuration parameters
  spec.parameters.dry_run
    boolean    Whether to simulate only the installation process
  spec.parameters.replace
    boolean    Whether to allow the reuse of existing names
  spec.parameters.recreate
    boolean    Whether to forcibly recreate resources
  spec.parameters.no_hooks
    boolean    Whether hooks are forbidden
  spec.parameters.reset_values
    boolean    Used for resetting **values** during the update
  spec.parameters.name_template
    string    Name template of the resources to be published
  spec.parameters.release_version
    integer    Source version for rollback
  spec.parameters.include_hooks
    boolean    Whether hooks are allowed during the update or deletion
  spec.namespace
    string    Namespace
  status.status
    string    Status
  status.Reason
    string    Reason for the change
  status.message
    string    Change details
  status.targetVersions.[N]
    array<string>    Target version
  status.currentVersion.id
    string    Add-on package version ID
  status.currentVersion.version
    string    Add-on version
  status.currentVersion.input.{*}
    object    Input
  status.currentVersion.stable
    boolean    Whether the add-on version is a stable release
  status.currentVersion.translate.{*}
    object    Translation information used by the GUI
  status.currentVersion.supportVersions.[N].category
    string    Supported cluster types
  status.currentVersion.supportVersions.[N].clusterType
    string    Supported cluster types (such as **BareMetal**, **VirtualMachine**, and **Windows**)
  status.currentVersion.supportVersions.[N].clusterVersion.[N]
    array<string>    Supported cluster versions (regular expressions are supported, for example, .* matches all cluster versions)
  status.currentVersion.creationTimestamp
    string    Record creation time
  status.currentVersion.updateTimestamp
    string    Record update time
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v3",
  "kind": "Addon",
  "metadata": {
    "creationTimestamp": "2023-07-03T10:57:43Z",
    "name": "everest",
    "uid": "******",
    "updateTimestamp": "2023-07-03T11:24:05Z"
  },
  "spec": {
    "addonTemplateLabels": [
      "Storage"
    ],
    "addonTemplateLogo": "******",
    "addonTemplateName": "everest",
    "addonTemplateType": "helm",
    "clusterID": "******",
    "description": "",
    "values": {
      "basic": {
        "bms_url": "******",
        "cluster_version": "v1.23",
        "driver_init_image_version": "2.1.30",
        "ecsEndpoint": "******",
        "everest_image_version": "2.1.30",
        "evs_url": "******",
        "iam_url": "******",
        "ims_url": "******",
        "obs_url": "******",
        "platform": "linux-amd64",
        "rbac_enabled": true,
        "sfs30_url": "******",
        "sfs_turbo_url": "******",
        "sfs_url": "******",
        "supportHcs": false,
        "swr_addr": "******",
        "swr_user": "hwofficial"
      },
      "custom": {
        "cluster_id": "******",
        "cluster_version": "v1.23.8-r0",
        "csi_attacher_detach_worker_threads": "60",
        "csi_attacher_worker_threads": "60",
        "default_vpc_id": "******",
        "disable_auto_mount_secret": false,
        "enable_node_attacher": false,
        "flow_control": {},
        "multiAZEnabled": false,
        "over_subscription": "80",
        "project_id": "******",
        "volume_attaching_flow_ctrl": "0"
      },
      "flavor": {
        "category": [
          "CCE",
          "Turbo"
        ],
        "description": "Has only one instance",
        "name": "Single",
        "replicas": 1,
        "resources": [
          {
            "limitsCpu": "250m",
            "limitsMem": "600Mi",
            "name": "everest-csi-controller",
            "requestsCpu": "250m",
            "requestsMem": "600Mi"
          },
          {
            "limitsCpu": "100m",
            "limitsMem": "300Mi",
            "name": "everest-csi-driver",
            "requestsCpu": "100m",
            "requestsMem": "300Mi"
          }
        ]
      },
      "systemAutoInject": {
        "cluster": {
          "clusterID": "******",
          "clusterNetworkMode": "vpc-router",
          "clusterVersion": "v1.23.8-r0"
        },
        "user": {
          "projectID": "******"
        }
      }
    },
    "version": "2.1.30"
  },
  "status": {
    "Reason": "addon upgrading",
    "currentVersion": {
      "creationTimestamp": "2023-05-12T16:10:05Z",
      "input": {
        "basic": {
          "bms_url": "******",
          "driver_init_image_version": "2.1.30",
          "ecsEndpoint": "******",
          "everest_image_version": "2.1.30",
          "evs_url": "******",
          "iam_url": "******",
          "ims_url": "******",
          "obs_url": "******",
          "platform": "******",
          "sfs30_url": "******",
          "sfs_turbo_url": "******",
          "sfs_url": "******",
          "supportHcs": false,
          "swr_addr": "******",
          "swr_user": "hwofficial"
        },
        "parameters": {
          "common": {
            "defaultVPCId": 1234567
          },
          "custom": {
            "cluster_id": "",
            "csi_attacher_detach_worker_threads": "60",
            "csi_attacher_worker_threads": "60",
            "default_vpc_id": "",
            "disable_auto_mount_secret": false,
            "enable_node_attacher": false,
            "flow_control": {},
            "multiAZEnabled": false,
            "over_subscription": "80",
            "project_id": "",
            "volume_attaching_flow_ctrl": "0"
          },
          "flavor1": {
            "description": "High available",
            "name": "HA",
            "replicas": 2,
            "resources": [
              {
                "limitsCpu": "250m",
                "limitsMem": "1500Mi",
                "name": "everest-csi-controller",
                "requestsCpu": "250m",
                "requestsMem": "600Mi"
              },
              {
                "limitsCpu": "500m",
                "limitsMem": "300Mi",
                "name": "everest-csi-driver",
                "requestsCpu": "100m",
                "requestsMem": "300Mi"
              }
            ]
          },
          "flavor2": {
            "description": "Has only one instance",
            "name": "Single",
            "replicas": 1,
            "resources": [
              {
                "limitsCpu": "250m",
                "limitsMem": "600Mi",
                "name": "everest-csi-controller",
                "requestsCpu": "250m",
                "requestsMem": "600Mi"
              },
              {
                "limitsCpu": "100m",
                "limitsMem": "300Mi",
                "name": "everest-csi-driver",
                "requestsCpu": "100m",
                "requestsMem": "300Mi"
              }
            ]
          },
          "flavor3": {
            "description": "custom resources",
            "name": "custom-resources",
            "replicas": 2,
            "resources": [
              {
                "limitsCpu": "250m",
                "limitsMem": "2000Mi",
                "name": "everest-csi-controller",
                "requestsCpu": "250m",
                "requestsMem": "1500Mi"
              },
              {
                "limitsCpu": "500m",
                "limitsMem": "300Mi",
                "name": "everest-csi-driver",
                "requestsCpu": "100m",
                "requestsMem": "300Mi"
              }
            ]
          }
        }
      },
      "stable": true,
      "translate": {
        "en_US": {
          "addon": {
            "changeLog": "",
            "description": ""
          },
          "description": {
            "Parameters.flavor1.description": "Deploy the add-on with two instances, delivering high availability but requiring more compute resources.",
            "Parameters.flavor1.name": "HA",
            "Parameters.flavor2.description": "Deploy the add-on with one instance.",
            "Parameters.flavor2.name": "Standalone",
            "Parameters.flavor3.name": "Custom"
          }
        },
        "fr_FR": {
          "addon": {
            "changeLog": "",
            "description": ""
          },
          "description": {
            "Parameters.flavor1.description": "Déployez avec deux instances, haute disponibilité.",
            "Parameters.flavor1.name": "HA",
            "Parameters.flavor2.description": "Déployez avec une seule instance.",
            "Parameters.flavor2.name": "Célibataire",
            "Parameters.flavor3.name": "Douane"
          }
        },
        "zh_CN": {
          "addon": {
            "changeLog": "",
            "description": ""
          },
          "description": {
            "Parameters.flavor1.description": "Dual-instance deployment that features high availability but requires more compute resources",
            "Parameters.flavor1.name": "High availability",
            "Parameters.flavor2.description": "Single-instance deployment",
            "Parameters.flavor2.name": "Single instance",
            "Parameters.flavor3.description": "Custom resource specifications for deployment",
            "Parameters.flavor3.name": "Custom"
          }
        }
      },
      "updateTimestamp": "2023-05-12T16:10:05Z",
      "version": "2.1.30"
    },
    "message": "",
    "status": "upgrading"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
