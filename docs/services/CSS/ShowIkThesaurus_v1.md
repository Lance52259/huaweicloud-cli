# ShowIkThesaurus

该接口用于查询自定义词库的加载状态。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/thesaurus`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定需查询词库状态的集群ID。
```

## 请求示例

```bash
hcloud CSS ShowIkThesaurus/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    加载状态。
    
    - Loaded表示加载成功。
    - Loading表示正在加载中。
    - Failed表示加载失败。
  bucket
    string    存放词库文件的OBS桶。
  mainObj
    string    主词库文件对象。
  stopObj
    string    停词词库文件对象。
  synonymObj
    string    同义词词库文件对象。
  staticMainObj
    string    静态主词词库文件对象。
  staticStopObj
    string    静态主词词库文件对象。
  extraMainObj
    string    Extra主词词库库文件对象。
  extraStopObj
    string    Extra停词词库对象。
  updateTime
    string    词库最近更新时间。
  updateDetails
    string    更新详情。
  clusterId
    string    指定配置自定义词库的集群ID。
  id
    string    词库的ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bucket": "test-bucket",
  "clusterId": "ea244205-d641-45d9-9dcb-ab2236bcd07e",
  "id": "e766bd5a-79b0-4d1a-8402-fdeb017a36d1",
  "mainObj": "word/main.txt",
  "operateStatus": "success",
  "status": "Loaded",
  "stopObj": "word/stop.txt",
  "synonymObj": "word/synonym.txt",
  "updateDetails": "allinstancesareloadedsuccessfully.",
  "updateTime": 1521184757000
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
