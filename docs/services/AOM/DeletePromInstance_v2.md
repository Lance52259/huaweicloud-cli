# DeletePromInstance

该接口用于卸载托管Prometheus实例。

- 云服务：AOM（AOM）
- 接口版本：v2
- 请求方式：`DELETE /v1/{{project_id}}/aom/prometheus`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Enterprise-Project-Id
    required    string    header    企业项目id。
    - 删除单个企业项目下实例，填写企业项目id。
  --prom_id
    required    string    query    Prometheus实例id。
```

## 请求示例

```bash
hcloud AOM DeletePromInstance/v2 --cli-profile=profileName --project_id=value --Enterprise-Project-Id=value --prom_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  {*}
    boolean    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "08****2a-8**b-4**5-b**1-d1********79": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.11017014",
  "error_msg": "prom instance not found",
  "trace_id": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
