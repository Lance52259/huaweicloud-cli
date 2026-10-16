# DownloadSlowLogFile

获取慢日志下载链接

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/{{node_id}}/slowlog-download`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
  --node_id
    required    string    path    节点ID。
```

## 请求示例

```bash
hcloud GaussDB DownloadSlowLogFile --cli-profile=profileName --project_id=value --instance_id=value --node_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  list.[N].job_id
    string    任务ID。
  list.[N].file_name
    string    文件名。
  list.[N].status
    string    状态。
    
    取值范围:
      - SUCCESS：表示下载链接已经生成完成。
      - EXPORTING：表示下载链接正在生成中。
      - FAILED： 表示下载链接生成失败。
  list.[N].file_size
    string    文件大小，单位：KB。
  list.[N].file_link
    string    下载链接。链接有效时间为5分钟。
  list.[N].create_at
    integer    创建时间。
  list.[N].updated_at
    integer    更新时间。
  count
    integer    条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "list": [
    {
      "create_at": 1723795967769,
      "file_link": "https://obs.cn-southwest-244.ulanqab.huawei.com:443/dbsbucket-0-cn-southwest-244-ea3ffcbdb5cc4b5789a77884f9******/62b83dfd385f4d96afa6c7afd36dad7b_gaussdbformysql_slowlog_download_20240816081247776?AWSAccessKeyId=********************\u0026Expires=1723796280\u0026response-cache-control=no-cache%2Cno-store\u0026Signature=51RXPvQJg2RSolfqCHOqF5********",
      "file_name": "62b83dfd385f4d96afa6c7afd36dad7b_gaussdbformysql_slowlog_download_20240816081247776",
      "file_size": 0,
      "job_id": "73a5f4df-a111-4e09-b543-5ff3863eda71",
      "status": "SUCCESS",
      "updated_at": 1723795980907
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
