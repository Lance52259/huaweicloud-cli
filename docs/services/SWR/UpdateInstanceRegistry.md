# UpdateInstanceRegistry

修改镜像同步的目标仓库

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/registries/{{registry_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --registry_id
    required    integer    path    同步仓库ID
  --credential.access_key
    required    string    body    访问ID
  --credential.access_secret
    required    string    body    访问密码
  --credential.type
    required    string    body    认证方式，目前只支持basic
  --insecure
    required    boolean    body    是否验证远程证书
  --name
    required    string    body    目标仓库名称，1-64字符组成，只能包含英文大小写、数字、汉字、中划线和下划线。
  --type
    required    string    body    仓库类型，swr-pro(开源harbor仓库)、swr-pro-internal(SWR企业版仓库)、huawei-SWR(SWR基础版仓库)
  --url
    required    string    body    目标仓库的地址
  --description
    optional    string    body    目标仓库描述
  --dns_conf.hosts.{*}
    optional    string    body    主机映射，键为域名，值为对应的 IP 地址
  --instance_id
    optional    string    body    企业仓库实例ID，当type为swr-pro-internal时必填
  --project_id
    optional    string    body    企业仓库实例所属的项目ID，当type为swr-pro-internal时必填
  --region_id
    optional    string    body    区域ID，当type为swr-pro-internal时必填
```

## 请求示例

1. 执行 `hcloud SWR UpdateInstanceRegistry --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR UpdateInstanceRegistry --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "credential": {
      "access_key": "value",
      "access_secret": "value",
      "type": "value"
    },
    "description": "value",
    "dns_conf": {
      "hosts": {
        "{*}": "value"
      }
    },
    "insecure": true,
    "instance_id": "value",
    "name": "value",
    "project_id": "value",
    "region_id": "value",
    "type": "value",
    "url": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "registry_id": 1
  }
}
```

```bash
hcloud SWR UpdateInstanceRegistry --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
