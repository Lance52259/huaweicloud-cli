# DownloadBatchCreateTemplate

下载批量导入任务模板

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/template`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --engine_type
    optional    string    query    数据库引擎。
    - postgresql
```

## 请求示例

```bash
hcloud DRS DownloadBatchCreateTemplate/v5 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    **参数解释**：
    
    错误码，当任务报错时返回的错误代码。
    
    **约束限制**：
    
    - 最小长度：12
    - 最大长度：12
    
    **取值范围**：
    
    格式为DRS.XXXXXX。
    
    **默认取值**：
    
    不涉及
  error_msg
    string    **参数解释**：
    
    错误详细信息，当任务执行失败时返回的具体错误描述。
    
    **约束限制**：
    
    - 最小长度：1
    - 最大长度：512
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
""
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10030009",
  "error_msg": "Download template file failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
