# UpdateIgnorePath

任务配置屏蔽目录

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/tasks/{{task_id}}/config-ignorepath`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务ID
  --ignore_path_settings.[N].checkbox_status
    optional    string    body    **参数解释：**
    屏蔽状态。
    **约束限制：**
    不涉及。
    **取值范围：**
    - unchecked：取消屏蔽
    - all：全部屏蔽
    - half：半屏蔽，用于目录，表示目录下部分子目录、文件需要屏蔽
    **默认取值：**
    不涉及。
  --ignore_path_settings.[N].file_path
    optional    string    body    **参数解释：**
    需要屏蔽的目录或文件路径。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud CodeArtsCheck UpdateIgnorePath --cli-profile=profileName --project_id=value --task_id=value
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
