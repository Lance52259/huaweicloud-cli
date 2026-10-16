# UpdateInstance

修改实例的节点、组织，目前仅支持添加、删除节点（IEF模式不支持添加、删除节点），添加、删除组织，共4种类型，每次操作只可以操作一种类型。此接口不支持包周期模式; 注意注册IEF节点时，IEF节点名称长度应该为4-24位的字符

- 云服务：BCS（BCS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/blockchains/{{blockchain_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --blockchain_id
    required    string    path    bcs 服务id
  --node_orgs.[N].name
    required    string    body    组织名称，IEF节点绑定模式下组织名与IEF节点名称保持一致。支持英文，数字，中文字符和中划线(-), 不能以中划线(-)开头，长度4-24个字符
  --node_orgs.[N].node_count
    required    integer    body    组织目标节点数, 1-2的正整数
  --is_delete_org
    optional    boolean    body    是否是删除组织
  --node_orgs.[N].pvc_name
    optional    string    body    pvc名称，添加组织时需要提供pvc_name。CCE模式必填
  --publicips.[N].id
    optional    string    body    ief节点id值
  --publicips.[N].public_ip_address
    optional    string    body    节点IP，填写节点所在的EIP地址
  --publicips.[N].status
    optional    string    body    节点状态，要使用此节点的话，该状态值必须为ACTIVE
```

## 请求示例

1. 执行 `hcloud BCS UpdateInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BCS UpdateInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_delete_org": true,
    "node_orgs": [
      {
        "name": "value",
        "node_count": 1,
        "pvc_name": "value"
      }
    ],
    "publicips": [
      {
        "id": "value",
        "public_ip_address": "value",
        "status": "value"
      }
    ]
  },
  "path": {
    "blockchain_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud BCS UpdateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  operation_id
    string    操作记录id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operation_id": "BCSSVC01-03-1617158790255323683"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "BCS.4006014",
  "error_msg": "Invalid Parameter quotasType : ecs"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "BCS.4010401",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "BCS.4030403",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "BCS.4040404",
  "error_msg": "Not Found:the url is not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "BCS.5000500",
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
