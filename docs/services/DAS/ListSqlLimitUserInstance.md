# ListSqlLimitUserInstance

获取用户实例

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instance/sql-limiting/get-user-instance-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine_type
    required    string    body    数据库引擎类型
  --page_num
    optional    integer    body    页码，取值范围 [0, 5000]，默认为 0
  --page_size
    optional    integer    body    查询记录数，取值范围 [0, 100]，默认为 20
```

## 请求示例

```bash
hcloud DAS ListSqlLimitUserInstance --cli-profile=profileName --project_id=value --engine_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  das_instances.[N].instance_id
    string    实例ID
  das_instances.[N].instance_name
    string    实例名称
  das_instances.[N].instance_status
    string    实例状态
  das_instances.[N].engine_version
    string    实例版本号
  das_instances.[N].engine_type
    string    引擎类型
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
