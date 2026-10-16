# ListLocalImageContainers

查询本地镜像的容器信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/local/containers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    required    string    header    Region ID
  --agent_id
    optional    string    query    Agent Id
  --container_id
    optional    string    query    容器id
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --image_digest
    optional    string    query    镜像digest
  --image_name
    optional    string    query    镜像名称
  --image_version
    optional    string    query    镜像版本
  --limit
    optional    integer    query    每页显示个数
  --offset
    optional    integer    query    偏移量：指定返回记录的开始位置
```

## 请求示例

1. 执行 `hcloud HSS ListLocalImageContainers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListLocalImageContainers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_id": "value",
    "container_id": "value",
    "enterprise_project_id": "value",
    "image_digest": "value",
    "image_name": "value",
    "image_version": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ListLocalImageContainers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  data_list.[N].agent_id
    string    Agent id
  data_list.[N].container_name
    string    容器名称
  data_list.[N].container_id
    string    容器ID
  data_list.[N].host_id
    string    服务器ID
  data_list.[N].host_name
    string    服务器名称
  data_list.[N].pod_id
    string    pod id
  data_list.[N].pod_name
    string    pod名称
  data_list.[N].private_ip
    string    私有IP地址
  data_list.[N].public_ip
    string    弹性公网IP地址
  data_list.[N].entry_point
    string    启动命令
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "xxx",
      "container_id": "xxx",
      "container_name": "xxx",
      "entry_point": "xxx",
      "host_id": "xxx",
      "host_name": "xxx",
      "pod_id": "xxx",
      "pod_name": "xxx",
      "private_ip": "xxx",
      "public_ip": "xxx"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
