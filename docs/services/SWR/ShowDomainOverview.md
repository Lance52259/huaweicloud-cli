# ShowDomainOverview

获取租户总览信息

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/manage/overview`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud SWR ShowDomainOverview --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain_id
    string    租户ID
  domain_name
    string    租户名称
  namspace_num
    integer    当前租户的命名空间个数
  repo_num
    integer    当前租户的仓库个数
  image_num
    integer    当前租户的镜像个数
  store_space
    number    当前租户存储大小
  downflow_size
    number    当前租户下载流量大小
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain_id": "08d353ac5800d23a0f49c019fd113760",
  "domain_name": "",
  "downflow_size": 0,
  "image_num": 36,
  "namspace_num": 36,
  "repo_num": 20,
  "store_space": 99.21
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
