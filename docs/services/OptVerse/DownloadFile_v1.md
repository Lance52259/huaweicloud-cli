# DownloadFile

下载文件

- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/chats/{{chat_id}}/file/{{filename}}/download`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Need-Content
    optional    boolean    header    **参数解释**：  
    返回文件内容。  
    **约束限制**：  
    不涉及
    **取值范围**：  
    * true：返回文件内容
    * false：不返回文件内容
    **默认取值**：  
    false
  --chat_id
    required    string    path    **参数解释**：
    对话ID。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-128]个字符。
    **默认取值**：
    不涉及
  --filename
    required    string    path    **参数解释**：
    问答ID。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-128]个字符。
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud OptVerse DownloadFile/v1 --cli-profile=profileName --project_id=value --chat_id=value --filename=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  download_url
    string    参数解释：
    对话ID。
    约束限制：
    不涉及
    取值范围：
    不涉及
    默认取值：
    不涉及
  content
    string    **参数解释**：  
    文件内容。  
    **约束限制**：  
    不涉及  
    **取值范围**：  
    不涉及
    **默认取值**：  
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "download_url": "56e0f1b0-ac10-46a5-8fa7-b26831d7d488"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
