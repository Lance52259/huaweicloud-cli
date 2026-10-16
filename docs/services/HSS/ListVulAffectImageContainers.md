# ListVulAffectImageContainers

查看受漏洞影响镜像的关联容器信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/vulnerability/{{image_id}}/containers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_id
    required    string    path    镜像id
  --agent_id
    required    string    query    Agent ID
  --image_digest
    required    string    query    镜像标识
  --image_name
    required    string    query    镜像名称
  --image_version
    required    string    query    镜像版本
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
```

## 请求示例

1. 执行 `hcloud HSS ListVulAffectImageContainers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListVulAffectImageContainers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "image_id": "value",
    "project_id": "value"
  },
  "query": {
    "agent_id": "value",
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
hcloud HSS ListVulAffectImageContainers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  data_list.[N].container_name
    string    容器名称
  data_list.[N].container_id
    string    容器ID
  data_list.[N].cluster_name
    string    集群名称
  data_list.[N].cluster_id
    string    集群ID
  data_list.[N].host_name
    string    节点名称
  data_list.[N].public_ip
    string    公网IP
  data_list.[N].private_ip
    string    私网IP
  data_list.[N].pod_name
    string    pod名称
  data_list.[N].pod_id
    string    pod id
  data_list.[N].namespace
    string    命名空间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cluster_id": "xxx",
      "cluster_name": "xxx",
      "container_id": "xxx",
      "container_name": "xxx",
      "host_name": "xxx",
      "namespace": "xxx",
      "pod_id": "xxx",
      "pod_name": "xxx",
      "private_ip": "xx",
      "public_ip": "xxx"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
