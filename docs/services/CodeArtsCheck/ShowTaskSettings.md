# ShowTaskSettings

查询任务的高级选项

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/tasks/{{task_id}}/settings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务ID
  --limit
    optional    integer    query    每页显示的数量，非必填
  --offset
    optional    integer    query    分页索引，偏移量，非必填
```

## 请求示例

```bash
hcloud CodeArtsCheck ShowTaskSettings --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  info.[N].key
    string    高级选项对应的名称
  info.[N].value
    string    高级选项对应的取值
  info.[N].option_value
    string    高级选项对应的可选项
  info.[N].description
    string    高级选项对应的中文描述
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "info": [
    {
      "description": "自定义镜像",
      "key": "customImage",
      "option_value": "",
      "value": "xxxxx"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.00000000",
  "error_msg": "网络繁忙，请稍后再试"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CC.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
