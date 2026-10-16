# ListInstanceConfigsV2

查询租户实例配置列表

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instance/configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页显示的条目数量，条目数量小于等于0时，自动转换为20，条目数量大于500时，自动转换为500
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
```

## 请求示例

```bash
hcloud APIG ListInstanceConfigsV2/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  size
    integer    本次返回的列表长度
  total
    integer    满足条件的记录数
  configs.[N].config_id
    string    配额编号
  configs.[N].config_name
    string    配额名称
  configs.[N].config_value
    string    配额值
    
    当前实例所在租户该配额对应的数量
  configs.[N].config_time
    string    配额创建时间
  configs.[N].remark
    string    配额描述
    - INSTANCE_NUM_LIMIT：租户可以创建的实例个数限制
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configs": [
    {
      "config_id": "1",
      "config_name": "INSTANCE_NUM_LIMIT",
      "config_time": 1597981093255,
      "config_value": "5",
      "remark": "xxx"
    }
  ],
  "size": 1,
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:instance_id. Please refer to the support documentation"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIC.7102",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIC.7106",
  "error_msg": "No permissions to request for the method"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIC.9000",
  "error_msg": "Failed to request internal service"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
