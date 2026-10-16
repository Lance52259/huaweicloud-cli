# GetStackTemplate

获取资源栈模板（GetStackTemplate）

此API用于获取资源栈最近一次部署终态使用的模板。

注：
当资源栈状态处于非终态（即以`IN_PROGRESS`结尾，详细见下方）状态时，资源栈处于转变阶段，此API获取资源栈上一次部署使用的模板。
只有当资源栈状态处于终态（即以`COMPLETE`或`FAILED`结尾，详细见下方）时，此API获取当前最新一次部署使用的模板。CREATION_COMPLETE除外，此时资源栈没有模板，返回404，并提示模板不存在

非终态状态包括但不限于以下状态：
  * 正在部署（DEPLOYMENT_IN_PROGRESS）
  * 正在回滚（ROLLBACK_IN_PROGRESS）
  * 正在删除（DELETION_IN_PROGRESS）

终态状态包括但不限于以下状态：
  * 生成空资源栈完成（CREATION_COMPLETE）
  * 部署失败（DEPLOYMENT_FAILED）
  * 部署完成（DEPLOYMENT_COMPLETE）
  * 回滚失败（ROLLBACK_FAILED）
  * 回滚完成（ROLLBACK_COMPLETE）
  * 删除失败（DELETION_FAILED）

如果获取成功，则以临时重定向形式返回模板下载链接（OBS Pre Signed地址，有效期为5分钟），大多数的客户端会进行自动重定向并下载模板；
如果未进行自动重定向，请参考HTTP的重定向规则获取模板下载链接，手动下载模板。

- 云服务：AOS（AOS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/stacks/{{stack_name}}/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Client-Request-Id
    required    string    header    用户指定的，对于此请求的唯一ID，用于定位某个请求，推荐使用UUID
  --stack_name
    required    string    path    资源栈的名称。此名字在domain_id+区域+project_id下应唯一，可以使用中文、大小写英文、数字、下划线、中划线。首字符需为中文或者英文，区分大小写。
  --access_control_source_ips
    optional    array<string>    query    允许访问资源栈模板的source ip列表，source ip应是具有CIDR表示法且带有子网掩码的IPv4地址。
  --access_control_source_vpc_ids
    optional    array<string>    query    允许访问资源栈模板的source vpc id列表， source vpc id应仅包含小写字母、数字或中划线。
  --stack_id
    optional    string    query    资源栈（stack）的唯一ID。
    
    此ID由资源编排服务在生成资源栈的时候生成，为UUID。
    
    由于资源栈名仅仅在同一时间下唯一，即用户允许先生成一个叫HelloWorld的资源栈，删除，再重新创建一个同名资源栈。
    
    对于团队并行开发，用户可能希望确保，当前我操作的资源栈就是我认为的那个，而不是其他队友删除后创建的同名资源栈。因此，使用ID就可以做到强匹配。
    
    资源编排服务保证每次创建的资源栈所对应的ID都不相同，更新不会影响ID。如果给予的stack_id和当前资源栈的ID不一致，则返回400
```

## 请求示例

1. 执行 `hcloud AOS GetStackTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOS GetStackTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "stack_name": "value"
  },
  "query": {
    "access_control_source_ips": [
      "value1"
    ],
    "access_control_source_vpc_ids": [
      "value1"
    ],
    "stack_id": "value"
  }
}
```

```bash
hcloud AOS GetStackTemplate --cli-profile=profileName --cli-jsonInput=request.json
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
