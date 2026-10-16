# DownloadOnlineDdlTaskLog

获取实例无锁变更任务日志记录下载链接。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/online-ddl-task/log/download`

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
    
    - en-us：英文。
    - zh-cn：中文。
    
    **默认取值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --task_id
    required    string    body    **参数解释**：
    
     无锁变更任务标识。
     获取方法请参见[查询无锁变更任务记录列表](https://support.huaweicloud.com/api-taurusdb/ListOnlineDdlTaskRecords.html)。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
     不涉及。
    
     **默认取值**：
     不涉及。
```

## 请求示例

```bash
hcloud GaussDB DownloadOnlineDdlTaskLog --cli-profile=profileName --project_id=value --instance_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  download_link
    string    **参数解释**：
    
    下载实例无锁变更任务日志的链接。
    
    **取值范围**：
      不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "download_link": "https://dbsbucket-0-cn-southwest-244-62abce8e673345ee86a883bffa39e22b.obs.cn-southwest-244.ulanqab.huawei.com:443/d02d68415fbe4d0c83cf3f205dbea01d_e635bd7a43244fb796c16f8de778f3e4in01_41f50f0f-5b7a-4d29-8a58-ad16c8592874.tar.gz?AWSAccessKeyId=F9HIDDGYSUHENTAHG82W\u0026Expires=1775725731\u0026response-cache-control=no-cache%2Cno-store\u0026Signature=qlAziDztYkIyX88nt9DCNc0TQHU%3D"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
