# ShowRepoTag

查询镜像仓库中指定tag的镜像

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/tags/{{tag}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --namespace
    required    string    path    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  --repository
    required    string    path    镜像仓库名称
  --tag
    required    string    path    镜像版本名称
```

## 请求示例

```bash
hcloud SWR ShowRepoTag --cli-profile=profileName --namespace=value --repository=value --tag=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    tag编号
  repo_id
    integer    仓库编号
  tag
    string    tag版本名称
  image_id
    string    镜像id
  manifest
    string    镜像manifest
  digest
    string    镜像hash值
  schema
    integer    docker协议版本，值为1或2
  path
    string    镜像pull地址，格式为swr.cn-north-1.myhuaweicloud.com/namespace/repository:tag
  internal_path
    string    cce集群内镜像pull路径，格式为 10.125.0.198:20202/namespace/repository:tag
  size
    integer    镜像大小，0 ~ 9223372036854775807
  is_trusted
    boolean    默认值为false
  created
    string    镜像创建时间，UTC时间格式，时间为UTC标准时间，用户需要根据本地时间计算偏移量；如东8区需要+8:00
  updated
    string    镜像更新时间，UTC时间格式，时间为UTC标准时间，用户需要根据本地时间计算偏移量；如东8区需要+8:00
  domain_id
    string    帐号ID
  tag_type
    integer    0：manifest类型；1：manifest list类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created": "2018-07-06T06:18:55Z",
  "digest": "sha256:57b605845a6367c34bfb6ea6477f16852f59aa1861a2b51d10ab77ae0a1dc9c3",
  "domain_id": "0503dda878000fed0f75c0096d70a960",
  "id": 0,
  "image_id": "741f24a795d6d93d7c6edd11780d63c13e16c39615dd9d223378a57a836f2ee6",
  "internal_path": "10.125.0.198:20202/namespace/busybox:latest",
  "is_trusted": false,
  "manifest": "{\"schemaVersion\":2,\"mediaType\":\"application/vnd.docker.distribution.manifest.v2+json\",\"config\":{\"mediaType\":\"application/vnd.docker.container.image.v1+json\",\"size\":1862,\"digest\":\"sha256:741f24a795d6d93d7c6edd11780d63c13e16c39615dd9d223378a57a836f2ee6\"},\"layers\":[{\"mediaType\":\"application/vnd.docker.image.rootfs.diff.tar.gzip\",\"size\":1292800,\"digest\":\"sha256:8ac8bfaff55af948c796026ee867448c5b5b5d9dd3549f4006d9759b25d4a893\"},{\"mediaType\":\"application/vnd.docker.image.rootfs.diff.tar.gzip\",\"size\":10240,\"digest\":\"sha256:77ddbf3a9fe11e81761a0f9df43a28e3e6f29bbb53c0c8cf71cd7efa69729aed\"}]}",
  "path": "swr.cn-north-1.myhuaweicloud.com/namespace/busybox:latest",
  "repo_id": 0,
  "schema": 2,
  "size": 1304902,
  "tag": "latest",
  "tag_type": 0,
  "updated": "2018-07-06T06:18:55Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
