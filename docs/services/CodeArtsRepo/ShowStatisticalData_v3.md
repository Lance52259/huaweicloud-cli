# ShowStatisticalData

获取仓库统计数据

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v1/repositories/{{repository_uuid}}/statistic-data`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repository_uuid
    required    string    path    仓库id
```

## 请求示例

```bash
hcloud CodeArtsRepo ShowStatisticalData/v3 --cli-profile=profileName --repository_uuid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error.code
    string    错误码
  error.message
    string    错误信息
  result.repoName
    string    仓库名称
  result.commitCount
    integer    提交次数
  result.repoSize
    string    仓库容量
  result.lastCommitTime
    string    最近一次提交时间
  result.codeLines
    integer    代码行数
  result.branchCount
    integer    分支数量
  result.archiveUrl
    string    代码仓下载地址
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "archiveUrl": "https://devcloud.cn-north-7.ulanqab.huawei.com/repo/v1/repo/repository/2111663431/archive",
    "branchCount": "222",
    "codeLines": "368965",
    "commitCount": "111",
    "lastCommitTime": "2020-01-01 11:11:11",
    "repoName": "repoName",
    "repoSize": "0.26 MB"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
