# ListServerConfigs

获取各个类型集群的全局配置

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`GET /v1/serverconfig`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud UCS ListServerConfigs --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  onpremises.versionsInfo.[N].kubernetesVersion
    string    Kubernetes集群版本
  onpremises.versionsInfo.[N].releaseVersion
    string    发布版本
  onpremises.versionsInfo.[N].ucsctlDownloadURL
    string    ucs-ctl工具下载链接
  onpremises.versionsInfo.[N].arch
    string    兼容CPU架构
  onpremises.versionsInfo.[N].obsEndpoint
    string    对象存储服务访问端点
  onpremises.versionsInfo.[N].packagePath
    string    软件包存储路径
  onpremises.versionsInfo.[N].imagesPackagePath
    string    镜像包存储路径
  onpremises.versionsInfo.[N].targetVersion
    string    目标版本
  federations.versionsInfo.[N].currentVersion.FederationVersion
    string    联邦版本
  federations.versionsInfo.[N].targetVersions.[N].FederationVersion
    string    联邦版本
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
