# ShowRepository

查询镜像仓库概要信息

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --namespace
    required    string    path    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  --repository
    required    string    path    镜像仓库名称
```

## 请求示例

```bash
hcloud SWR ShowRepository --cli-profile=profileName --namespace=value --repository=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    仓库编号
  ns_id
    integer    组织编号
  name
    string    仓库名称
  category
    string    仓库类型（计划改造，每个镜像会有多个lable标示）
  description
    string    仓库描述信息
  creator_id
    string    仓库创建者id
  creator_name
    string    仓库创建者
  size
    integer    仓库大小
  is_public
    boolean    仓库是否为公共仓库，值为true或false
  num_images
    integer    仓库中镜像个数，0 ~ 9223372036854775807
  num_download
    integer    仓库下载次数
  url
    string    仓库logo图片的URL，URL格式。（暂时未用）
  path
    string    镜像pull路径，格式为 swr.cn-north-1.myhuaweicloud.com/namespace/repository
  internal_path
    string    镜像pull路径，格式为 10.125.0.198:20202/namespace/repository
  created
    string    仓库创建时间，UTC日期格式，时间为UTC标准时间，用户需要根据本地时间计算偏移量；如东8区需要+8:00
  updated
    string    仓库更新时间，UTC日期格式，时间为UTC标准时间，用户需要根据本地时间计算偏移量；如东8区需要+8:00
  domain_id
    string    帐号ID
  priority
    integer    镜像排序优先级
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "category": "other",
  "created": "2017-08-17T12:00:03.915153267Z",
  "creator_id": "1",
  "creator_name": "admin",
  "description": "containerops",
  "domain_id": "da44776c316c4a99b3683bb174f8821b",
  "id": 0,
  "internal_path": "10.125.0.198:20202/namespace/repository",
  "is_public": false,
  "name": "busybox",
  "ns_id": 0,
  "num_download": 0,
  "num_images": 0,
  "path": "swr.cn-north-1.myhuaweicloud.com/namespace/repository",
  "priority": 0,
  "size": 2099575,
  "updated": "2017-08-17T12:00:03.915153267Z",
  "url": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
