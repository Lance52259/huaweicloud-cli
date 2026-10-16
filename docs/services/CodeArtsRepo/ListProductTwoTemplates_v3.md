# ListProductTwoTemplates

获取一个项目下可以设置为公开状态的仓库列表

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v3
- 请求方式：`GET /v2/projects/{{project_uuid}}/repositories/template-status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_uuid
    required    string    path    项目ID，获取方式请参见[获取项目ID](codehub_api_0014.xml)。
  --page_no
    optional    integer    query    分页页数
  --page_size
    optional    integer    query    每页数据数
```

## 请求示例

```bash
hcloud CodeArtsRepo ListProductTwoTemplates/v3 --cli-profile=profileName --project_uuid=value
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
  result.repos.[N].uuid
    string    仓库的uuid
  result.repos.[N].repo_id
    string    仓库ID
  result.repos.[N].repo_name
    string    仓库名称
  result.repos.[N].ssh_url
    string    仓库SSH地址
  result.repos.[N].code_url
    string    仓库HTTPS地址
  result.repos.[N].detail_url
    string    仓库预览地址
  result.total_count
    integer    仓库总数
  status
    string    响应状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "repos": [
      {
        "code_url": "https://repo.alpha.devcloud.inhuawei.com/CHEN_TEST00001/DDDDDDDD.git",
        "detail_url": "https://alpha.devcloud.inhuawei.com/repo/487773/home",
        "repo_id": 487773,
        "repo_name": "DDDDDDDD",
        "ssh_url": "git@repo.alpha.devcloud.inhuawei.com:CHEN_TEST00001/DDDDDDDD.git",
        "uuid": "36f532939c4b4e2191c10f5353ccf34c"
      }
    ],
    "total_count": 100
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
