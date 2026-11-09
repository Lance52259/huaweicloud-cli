# UpdateTaskSettings

任务配置高级选项，如自定义镜像

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/tasks/{{task_id}}/settings`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务ID
  --task_advanced_settings.[N].key
    optional    string    body    **参数解释：**
    高级配置对应的名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    - customImage：自定义镜像。
    - includePaths：检查目录。
    **默认取值：**
    不涉及。
  --task_advanced_settings.[N].value
    optional    string    body    **参数解释：**
    高级配置对应的取值。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为[1~1000]个字符。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsCheck UpdateTaskSettings --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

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
