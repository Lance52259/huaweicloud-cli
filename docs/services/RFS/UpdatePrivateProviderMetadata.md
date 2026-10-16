# UpdatePrivateProviderMetadata

更新私有provider元数据（UpdatePrivateProviderMetadata）

更新当前私有provider的元数据信息

  * 目前只支持更新私有provider的描述
  * 如果需要创建新的版本，请调用CreatePrivateProviderVersion
  * 更新为增量更新，即如果某个参数不提供，则保持原始值
  * 如果请求中没有需要被更新的参数，则返回400。注意：即使更新原始值和目标值一致也被认为是有效更新
  * 更新后私有provider的更新时间（update_time）也会被更新
  * 如果provider_name和provider_id同时存在，则资源编排服务会检查是否两个匹配，如果不匹配则会返回400。

- 云服务：RFS（RFS）
- 接口版本：v1
- 请求方式：`PATCH /v1/private-providers/{{provider_name}}/metadata`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --Client-Request-Id
    required    string    header    用户指定的，对于此请求的唯一Id，用于定位某个请求，推荐使用UUID
  --provider_name
    required    string    path    私有provider（private-provider）的名称。此名字在domain_id+region下应唯一，可以使用小写英文、数字、中划线。仅支持以小写英文、数字开头结尾。
  --provider_description
    optional    string    body    私有provider（private-provider）的描述。可用于客户识别被管理的私有provider。
  --provider_id
    optional    string    body    私有provider（private-provider）的唯一Id。
    
    此Id由资源编排服务在生成provider的时候生成，为UUID。
    
    由于私有provider名仅仅在同一时间下唯一，即用户允许先生成一个叫HelloWorld的私有provider，删除，再重新创建一个同名私有provider。
    
    对于团队并行开发，用户可能希望确保，当前我操作的私有provider就是我以为的那个，而不是其他队友删除后创建的同名私有provider。因此，使用Id就可以做到强匹配。
    
    资源编排服务保证每次创建的私有provider所对应的Id都不相同，更新不会影响Id。如果给予的provider_id和当前provider的Id不一致，则返回400
```

## 请求示例

1. 执行 `hcloud RFS UpdatePrivateProviderMetadata --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RFS UpdatePrivateProviderMetadata --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "provider_description": "value",
    "provider_id": "value"
  },
  "path": {
    "provider_name": "value"
  }
}
```

```bash
hcloud RFS UpdatePrivateProviderMetadata --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
