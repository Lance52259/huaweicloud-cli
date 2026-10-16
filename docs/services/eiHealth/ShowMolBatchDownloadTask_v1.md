# ShowMolBatchDownloadTask

查询分子或分子复合物批量下载任务详情

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-common/toolkit/batch-download/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID。
  --task_id
    required    string    path    下载任务ID。
```

## 请求示例

```bash
hcloud eiHealth ShowMolBatchDownloadTask/v1 --cli-profile=profileName --project_id=value --eihealth_project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    任务状态：WAITING、RUNNING、FINISHED、CANCELLED、ABNORMAL、FAILED
  filename
    string    下载文件名
  out_dir
    string    下载路径
  progress.overall
    number    整体进度
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "filename": "Docking-202401091947-6sn7_complex_7abc.zip",
  "out_dir": "zb_test:/a/b/Docking-202401091947-6sn7_complex_7abc.zip",
  "status": "FINISHED"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
