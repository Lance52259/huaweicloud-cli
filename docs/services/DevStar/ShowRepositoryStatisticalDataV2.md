# ShowRepositoryStatisticalDataV2

查询代码仓库的统计信息,包括代码仓的名称,代码行数等信息

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`GET /v2/repositories/{{repository_id}}/statistical-data`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --repository_id
    required    string    path    代码仓库id
```

## 请求示例

```bash
hcloud DevStar ShowRepositoryStatisticalDataV2 --cli-profile=profileName --repository_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    代码仓的名称
  commit_number
    integer    提交数量
  git_repo_cap
    string    Git库容量
  last_commit_time
    string    近一次提交时间
  code_lines
    integer    代码行数
  branch_number
    integer    分支数量
  detail_url
    string    代码仓路径url
  download_url
    string    代码仓下载url
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "branch_number": 6,
  "code_lines": 1236382,
  "commit_number": 16,
  "detail_url": "https://xxx/codehub/498232/home",
  "download_url": "https://xxx/592017/repository/archive?sha=master\u0026format=zip",
  "git_repo_cap": "273.07MB",
  "last_commit_time": "2019-02-14 13:24:51",
  "name": "codehub_文字转译"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
