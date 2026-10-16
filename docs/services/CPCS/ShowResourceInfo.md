# ShowResourceInfo

查询租户的资源分布信息

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/resource-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CPCS ShowResourceInfo --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cloud_service.service_num
    integer    当前租户开通的云原生密码服务数量（只统计白名单服务情况）
  cloud_service.resource_num
    integer    当前租户云原生密码服务的资源实例总和
  cloud_service.resource_distribution.kms
    integer    密钥管理服务密钥数量
  ccsp_service.cluster_num
    integer    当前租户拥有的密码服务集群数量
  ccsp_service.instance_num
    integer    当前租户拥有的密码服务实例数量
  ccsp_service.instance_quota
    integer    当前租户的可创建的密码服务实例配额数
  ccsp_service.instance_distribution.encrypt_decrypt
    integer    加解密服务实例数量
  ccsp_service.instance_distribution.sign_verify
    integer    签名验签服务实例数量
  ccsp_service.instance_distribution.kms
    integer    密钥管理服务实例数量
  ccsp_service.instance_distribution.timestamp
    integer    时间戳服务实例数量
  ccsp_service.instance_distribution.colla_sign
    integer    协同签名服务实例数量
  ccsp_service.instance_distribution.otp
    integer    动态口令服务实例数量
  ccsp_service.instance_distribution.db_encrypt
    integer    数据库加密服务实例数量
  ccsp_service.instance_distribution.file_encrypt
    integer    文件加密服务实例数量
  ccsp_service.instance_distribution.digit_seal
    integer    电子签章服务实例数量
  ccsp_service.instance_distribution.ssl_vpn
    integer    ssl vpn服务实例数量
  vsm.cluster_num
    integer    当前租户拥有的vsm集群数量
  vsm.cpcs_cluster_num
    integer    当前租户名下由cpcs代创建和管理的vsm集群数量
  vsm.instance_num
    integer    当前租户拥有的vsm实例总数
  vsm.cpcs_instance_num
    integer    当前租户名下由cpcs代创建和管理的vsm实例总数
  vsm.instance_quota
    integer    当前租户被分配的vsm实例配额数
  app.app_num
    integer    当前租户在cpcs创建的简单应用数量
  kms.total_num
    integer    KMS密钥数量
  kms.result.aes_256
    integer    AES_256算法密钥数量
  kms.result.sm4
    integer    SM4算法密钥数量
  kms.result.rsa_2048
    integer    RSA_2048算法密钥数量
  kms.result.rsa_3072
    integer    RSA_3072算法密钥数量
  kms.result.rsa_4096
    integer    RSA_4096算法密钥数量
  kms.result.ec_p256
    integer    EC_P256算法密钥数量
  kms.result.ec_p384
    integer    EC_P384务算法密钥数量
  kms.result.sm2
    integer    SM2算法密钥数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app": {
    "app_num": 20
  },
  "ccsp_service": {
    "cluster_num": 10,
    "instance_distribution": {
      "colla_sign": 4,
      "db_encrypt": 4,
      "digit_seal": 4,
      "encrypt_decrypt": 10,
      "file_encrypt": 6,
      "kms": 4,
      "otp": 4,
      "sign_verify": 4,
      "ssl_vpn": 2,
      "timestamp": 4
    },
    "instance_num": 46,
    "instance_quota": 80
  },
  "cloud_service": {
    "resource_distribution": {
      "kms": 10
    },
    "resource_num": 10,
    "service_num": 1
  },
  "kms": {
    "result": {
      "aes_256": 10,
      "ec_p256": 4,
      "ec_p384": 4,
      "rsa_2048": 4,
      "rsa_3072": 4,
      "rsa_4096": 4,
      "sm2": 6,
      "sm4": 4
    },
    "total_num": 40
  },
  "vsm": {
    "cluster_num": 10,
    "cpcs_cluster_num": 7,
    "cpcs_instance_num": 21,
    "instance_num": 30,
    "instance_quota": 40
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
