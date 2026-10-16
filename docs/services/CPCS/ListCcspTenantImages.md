# ListCcspTenantImages

查询密码服务的镜像

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/images`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_name
    optional    string    query    镜像名称
  --limit
    optional    integer    query    指定查询返回记录条数，默认值10
  --offset
    optional    integer    query    索引位置，从offset指定的下一条数据开始查询默认值为0
  --service_type
    optional    string    query    镜像所属的服务类型：
    - **ENCRYPT_DECRYPT** : 加解密服务；
    - **SIGN_VERIFY** : 签名验签服务；
    - **KMS** : 密钥管理服务；
    - **TIMESTAMP** : 时间戳服务；
    - **COLLA_SIGN** : 协同签名服务；
    - **OTP** : 动态令牌服务；
    - **DB_ENCRYPT** : 数据库加密服务；
    - **FILE_ENCRYPT** : 文件加密服务
    - **TIMESTAMP** : 时间戳服务；
    - **DIGIT_SEAL** : 电子签章服务；
    - **SSL_VPN** : ssl vpn服务；
  --sort_dir
    optional    string    query    排序方向，支持以下值：
    - **DESC** : 降序（默认）
    - **ASC** : 升序
  --sort_key
    optional    string    query    排序属性，目前支持以下属性：
    - **create_time** : 镜像的创建时间（默认）
```

## 请求示例

1. 执行 `hcloud CPCS ListCcspTenantImages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPCS ListCcspTenantImages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "image_name": "value",
    "limit": 1,
    "offset": 1,
    "service_type": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud CPCS ListCcspTenantImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    满足条件的镜像总数
  result.[N].image_id
    string    镜像ID
  result.[N].image_name
    string    镜像名称
  result.[N].service_type
    string    镜像所属的服务
  result.[N].arch_type
    string    镜像的系统架构：
    - **X86_64** : X86
    - **ARRCH** : ARM
  result.[N].specification_id
    string    规格ID
  result.[N].create_time
    string    镜像的录入时间，UNIX时间戳，单位毫秒
  result.[N].version_type
    string    版本类型
  result.[N].trust_domain
    string    domain白名单列表，多个之间用逗号分隔
  result.[N].vendor_name
    string    厂商名称
  result.[N].vendor_image_version
    string    厂商版本号
  result.[N].ccsp_version_need
    string    密码服务依赖的(厂商)平台版本号
  result.[N].hw_image_version
    string    华为版本号
  result.[N].description
    string    描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "arch_type": "X86_64",
      "create_time": "1702181694618",
      "image_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfcbe",
      "image_name": "test",
      "service_type": "SIGN_VERIFY",
      "specification_id": "a6bbf0be-79f3-4f66-858a-0fdcb96dfbcd"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
