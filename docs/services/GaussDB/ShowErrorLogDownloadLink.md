# ShowErrorLogDownloadLink

错误日志下载。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/{{node_id}}/errorlog-download`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：            
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    - en-us
    - zh-cn
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --node_id
    required    string    path    **参数解释**：
    
    节点ID。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，前面为UUID，后缀为no07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

```bash
hcloud GaussDB ShowErrorLogDownloadLink --cli-profile=profileName --project_id=value --instance_id=value --node_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**：
    
    数量。
    
    **取值范围**：
    
    不涉及。
  list.[N].job_id
    string    **参数解释**：
    
    任务ID。
    
    **取值范围**：
    
    不涉及。
  list.[N].file_name
    string    **参数解释**：
    
    日志文件名称。
    
    **取值范围**：
    
    不涉及。
  list.[N].status
    string    **参数解释**：
    
    状态。
    
    **取值范围**：
    
    不涉及。
  list.[N].file_size
    string    **参数解释**：
    
    文件大小。
    
    **取值范围**：
    
    不涉及。
  list.[N].file_link
    string    **参数解释**：
    
    文件下载链接。
    
    **取值范围**：
    
    不涉及。
  list.[N].create_at
    integer    **参数解释**：
    
    创建时间。
    
    **取值范围**：
    
    不涉及。
  list.[N].updated_at
    integer    **参数解释**：
    
    更新时间。
    
    **取值范围**：
    
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "list": {
    "create_at": "1756813099162,",
    "file_link": "https://dbs-8-cn-southwest-244-daa9b64ec3384882a3309ffee81-taurusbackup.obs.cn-southwest-244.ulanqab.huawei.com:443/bf8980ee81094baeb4a22193e6a23bcb_taurusdb_errorlog_download_20250902113819162?AWSAccessKeyId=EOCHIO6KJTEGELBPOMOJ\u0026Expires=1756813414\u0026response-cache-control=no-cache%2Cno-store\u0026Signature=YOLQZ4lesVp5Ak71YPYcsD87yW0%3D",
    "file_name": "bf8980ee81094baeb4a22193e6a23bcb_taurusdb_errorlog_download_20250902113819162",
    "file_size": "3",
    "job_id": "62c263e1-b8dc-4f3c-a76c-3175d13d5003",
    "status": "SUCCESS",
    "updated_at": 1756813109903
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
