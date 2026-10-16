# CheckStarrocksParams

对比实例参数和默认模板的差异

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/configurations/starrocks/comparison`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --source_configuration_id
    required    string    body    需要进行比较的源参数模板ID。通过ListStarrocksInstanceInfo接口获得。
```

## 请求示例

```bash
hcloud GaussDB CheckStarrocksParams --cli-profile=profileName --project_id=value --source_configuration_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  differences.[N].parameter_name
    string    参数名称。
  differences.[N].source_value
    string    源参数模板中的参数值。
  differences.[N].target_value
    string    目标参数模板中的参数值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "differences": [
    {
      "parameter_name": "thrift_server_max_worker_threads",
      "source_value": "2048",
      "target_value": "4096"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
