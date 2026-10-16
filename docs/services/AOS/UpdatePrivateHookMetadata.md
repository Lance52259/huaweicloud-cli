# UpdatePrivateHookMetadata

更新私有hook元数据（UpdatePrivateHookMetadata）

更新当前私有hook的元数据信息

  * 目前支持更新私有hook的描述、默认版本、配置。
  * 如果需要创建新的版本，请调用CreatePrivateHookVersion。
  * 更新为增量更新，即如果某个参数不提供，则保持原始值。
  * 如果请求中没有需要被更新的参数（如请求中没有任何内容，或仅有hook_id），则返回400。注意：即使更新原始值和目标值一致也被认为是有效更新
  * 更新后私有hook的更新时间（update_time）也会被更新
  * 若hook_name和hook_id同时存在，则资源编排服务会检查是否两个匹配，如果不匹配则会返回400。

- 云服务：AOS（AOS）
- 接口版本：v1
- 请求方式：`PATCH /v1/private-hooks/{{hook_name}}/metadata`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --Client-Request-Id
    required    string    header    用户指定的，对于此请求的唯一Id，用于定位某个请求，推荐使用UUID
  --hook_name
    required    string    path    私有hook的名字。此名字在domain_id+region下应唯一，可以使用中文、大小写英文、数字、下划线、中划线。首字符需为中文或者英文，区分大小写。
  --configuration.failure_mode
    optional    string    body    指定私有hook校验失败后的行为，有效值为FAIL或WARN，默认值为WARN。
    
    FAIL：指定此私有hook校验失败后资源栈将停止部署，资源栈状态将更新为DEPLOYMENT_FAILED。
    WARN：指定此私有hook校验失败后仅通过资源栈事件展示警告消息，但不影响资源栈部署。
  --configuration.target_stacks
    optional    string    body    指定私有hook生效的目标资源栈，有效值为NONE或ALL，默认值为NONE。
    
    NONE：指定此私有hook不会作用于任何资源栈
    ALL：指定此私有hook将会应用于账号下的所有资源栈
  --default_version
    optional    string    body    私有hook的默认版本号。版本号必须遵循语义化版本号（Semantic Version），为用户自定义。
  --hook_description
    optional    string    body    私有hook的描述。可用于客户识别创建的私有hook。可通过UpdatePrivateHook API更新私有hook的描述。
  --hook_id
    optional    string    body    私有hook（private-hook）的唯一Id。
    
    此Id由资源编排服务在生成私有hook的时候生成，为UUID。
    
    由于私有hook名称仅仅在同一时间下唯一，即用户允许先生成一个叫HelloWorld的私有hook，删除，再重新创建一个同名私有hook。
    
    对于团队并行开发，用户可能希望确保，当前我操作的私有hook就是我认为的那个，而不是其他队友删除后创建的同名私有hook。因此，使用Id就可以做到强匹配。
    
    资源编排服务保证每次创建的私有hook所对应的Id都不相同，更新不会影响Id。如果给予的hook_id和当前hook的Id不一致，则返回400。
```

## 请求示例

1. 执行 `hcloud AOS UpdatePrivateHookMetadata --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOS UpdatePrivateHookMetadata --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "configuration": {
      "failure_mode": "value",
      "target_stacks": "value"
    },
    "default_version": "value",
    "hook_description": "value",
    "hook_id": "value"
  },
  "path": {
    "hook_name": "value"
  }
}
```

```bash
hcloud AOS UpdatePrivateHookMetadata --cli-profile=profileName --cli-jsonInput=request.json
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
### 错误响应示例（HTTP 409）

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
