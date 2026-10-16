# CreatePrivateHookVersion

创建私有hook版本（CreatePrivateHookVersion）

创建私有hook版本，创建私有hook版本后需要调用UpdatePrivateHook API设置为默认版本才能生效。

  * 版本号遵循语义化版本号（Semantic Version），为用户自定义。
  * 若hook_name和hook_id同时存在，则资源编排服务会检查是否两个匹配，如果不匹配则会返回400。
  * 资源编排服务会对私有hook进行校验，如文件大小，策略文件语法校验等。若存在错误，则会创建失败。

- 云服务：AOS（AOS）
- 接口版本：v1
- 请求方式：`POST /v1/private-hooks/{{hook_name}}/versions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --Client-Request-Id
    required    string    header    用户指定的，对于此请求的唯一Id，用于定位某个请求，推荐使用UUID
  --hook_name
    required    string    path    私有hook的名字。此名字在domain_id+region下应唯一，可以使用中文、大小写英文、数字、下划线、中划线。首字符需为中文或者英文，区分大小写。
  --hook_version
    required    string    body    私有hook的版本号。版本号必须遵循语义化版本号（Semantic Version），为用户自定义。
  --hook_id
    optional    string    body    私有hook（private-hook）的唯一Id。
    
    此Id由资源编排服务在生成私有hook的时候生成，为UUID。
    
    由于私有hook名称仅仅在同一时间下唯一，即用户允许先生成一个叫HelloWorld的私有hook，删除，再重新创建一个同名私有hook。
    
    对于团队并行开发，用户可能希望确保，当前我操作的私有hook就是我认为的那个，而不是其他队友删除后创建的同名私有hook。因此，使用Id就可以做到强匹配。
    
    资源编排服务保证每次创建的私有hook所对应的Id都不相同，更新不会影响Id。如果给予的hook_id和当前hook的Id不一致，则返回400。
  --hook_version_description
    optional    string    body    私有hook版本的描述。可用于客户识别创建私有hook的版本。注意：hook版本为不可更新（immutable），所以该字段不可更新，如果需要更新，请删除后重建。
  --policy_body
    optional    string    body    策略内容。仅支持OPA开源引擎识别的，以Rego（https://www.openpolicyagent.org/docs/latest/policy-language/）语言编写的策略模板。
    
    policy_body和policy_uri 必须有且只有一个存在
  --policy_uri
    optional    string    body    策略文件的OBS地址。内容仅支持OPA开源引擎识别的，以Rego（https://www.openpolicyagent.org/docs/latest/policy-language/）语言编写的策略模板。
    
    请确保OBS地址所在局点与使用RFS服务局点一致。
    
    策略文件当前支持单文件或zip压缩包，单文件需要以".rego"结尾，压缩包当前只支持zip格式，文件需要以`.zip`结尾。
    
    关于策略文件的校验要求如下：
      * 文件必须是UTF8编码
      * 创建时会对大小、格式、语法等进行校验
      * 策略文件必须是UTF-8编码
      * 单文件或压缩包解压前后的大小应控制在1MB以内
      * 压缩包内的文件数量不能超过100个
      * 压缩包内的文件路径最长为2048
      * 压缩包内的文件名最长为255个字节
    
    policy_uri和policy_body必须有且只有一个存在
```

## 请求示例

1. 执行 `hcloud AOS CreatePrivateHookVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOS CreatePrivateHookVersion --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "hook_id": "value",
    "hook_version": "value",
    "hook_version_description": "value",
    "policy_body": "value",
    "policy_uri": "value"
  },
  "path": {
    "hook_name": "value"
  }
}
```

```bash
hcloud AOS CreatePrivateHookVersion --cli-profile=profileName --cli-jsonInput=request.json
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
