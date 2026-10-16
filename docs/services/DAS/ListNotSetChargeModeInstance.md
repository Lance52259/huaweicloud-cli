# ListNotSetChargeModeInstance

获取未设置付费的实例列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/clouddba/get-not-set-charge-mode-instance`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine_type
    optional    string    query    数据库引擎类型
  --instance_id
    optional    string    query    实例ID
```

## 请求示例

```bash
hcloud DAS ListNotSetChargeModeInstance --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_list.[N].instance_id
    string    实例ID，实例的唯一标识
  instance_list.[N].instance_name
    string    实例名称
  instance_list.[N].engine_type
    string    数据库引擎类型。取值范围：mysql、sqlserver、postgresql、taurus、gaussdbv5、mongodb
  quota_status
    integer    付费状态。取值范围：0（免费实例）、1（付费实例）
  quota_num
    integer    开通配额总数
  used_num
    integer    已使用配额数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
