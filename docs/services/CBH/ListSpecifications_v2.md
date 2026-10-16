# ListSpecifications

查询云堡垒机规格信息。

- 云服务：CBH（CBH）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cbs/instance/specification`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    query    查询云堡垒机规格当前动作。
    - create：查询可创建云堡垒机规格信息
    - update：查询可变更云堡垒机规格信息
  --spec_code
    optional    string    query    云堡垒机规格信息，当action为update时此字段必填。
```

## 请求示例

```bash
hcloud CBH ListSpecifications/v2 --cli-profile=profileName --project_id=value --action=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].resource_spec_code
    string    云堡垒机规格名称。
  [N].ecs_system_data_size
    integer    云堡垒机系统盘磁盘大小，单位GB。
  [N].cpu
    integer    云堡垒机CPU核心数。
  [N].ram
    integer    云堡垒机内存大小，单位GB。
  [N].asset
    integer    云堡垒机资产数量。
  [N].connection
    integer    云堡垒机最大连接数。
  [N].type
    string    云堡垒机规格类型。
    - basic：标准版
    - enhance：专业版
  [N].data_disk_size
    number    云堡垒机数据盘大小，单位TB。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "asset": 10,
    "connection": 10,
    "cpu": 4,
    "data_disk_size": 1,
    "ecs_system_data_size": 10,
    "ram": 8,
    "resource_spec_code": "cbh.basic.xxx",
    "type": "basic"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "description": "请求参数错误。",
  "error_code": 400
}
```
### 错误响应示例（HTTP 401）

```json
{
  "description": "校验TOKEN失败",
  "error_code": 401
}
```
### 错误响应示例（HTTP 403）

```json
{
  "description": "租户无权限操作",
  "error_code": 403
}
```
### 错误响应示例（HTTP 404）

```json
{
  "description": "没有找到CBH资源",
  "error_code": 404
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
