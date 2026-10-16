# ListK8sDaemonSets

查询daemonsets基本信息列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/kubernetes/daemonsets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    必填
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --cluster_name
    optional    string    query    **参数解释**:
    所属集群名称，用作查询参数。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    无
  --daemonset_name
    optional    string    query    **参数解释**:
    daemonset名称，用作查询参数。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    无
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
  --namespace_name
    optional    string    query    **参数解释**:
    命名空间名称，用作查询参数。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    无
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

1. 执行 `hcloud HSS ListK8sDaemonSets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListK8sDaemonSets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "daemonset_name": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "namespace_name": "value",
    "offset": 1
  }
}
```

```bash
hcloud HSS ListK8sDaemonSets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    daemonset总量
  data_list.[N].name
    string    **参数解释**:
    daemonset名称。
    **取值范围**:
    字符长度0-256位
  data_list.[N].namespace_name
    string    **参数解释**:
    命名空间名称。
    **取值范围**:
    字符长度0-256位
  data_list.[N].cluster_id
    string    **参数解释**:
    集群的唯一标识ID，用于唯一确定DaemonSet所属的集群实例。
    **取值范围**:
    符合标准UUID格式，字符串长度36位
  data_list.[N].cluster_type
    string    **参数解释**:
    DaemonSet所属集群的部署类型，用于区分不同云厂商或部署模式的集群。
    **取值范围**:
    k8s（原生集群）、cce（CCE集群）、ali（阿里云集群）、tencent（腾讯云集群）、azure（微软云集群）、aws（亚马逊集群）、self_built_hw（华为云自建集群）、self_built_idc（IDC自建集群）
  data_list.[N].cluster_name
    string    **参数解释**:
    集群名称。
    **取值范围**:
    字符串长度0-256
  data_list.[N].status
    string    **参数解释**:
    DaemonSet的运行状态，用于标识当前实例的运行健康度；
    **取值范围**:
    Running（正常运行）、Failed（存在异常）
  data_list.[N].pods_num
    integer    **参数解释**:
    当前DaemonSet对应的Pod实例总数量；
    **取值范围**:
    非负整数，单位为个，最小值0，无上限（取决于集群资源）
  data_list.[N].image_name
    string    **参数解释**:
    DaemonSet实例所使用的容器镜像的完整名称，包含镜像仓库、镜像名及标签；
    **取值范围**:
    符合容器镜像命名规范，字符长度1 - 256位
  data_list.[N].match_labels.[N].key
    string    标签名称
  data_list.[N].match_labels.[N].val
    string    标签值
  data_list.[N].create_time
    integer    **参数解释**:
    DaemonSet资源的创建时间；
    **取值范围**:
    以毫秒级时间戳格式返回，取值为非负长整数，对应UTC时间1970 - 01 - 01起的毫秒数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cluster_id": "a03efb0c-xxxx-xxxx-xxxx-0255ac100b0b",
      "cluster_name": "glz-2451",
      "cluster_type": "cce",
      "create_time": 1720765124000,
      "image_name": "base-node-problem-detector:1.19.8",
      "match_labels": [
        {
          "key": "app.kubernetes.io/name",
          "val": "npd"
        },
        {
          "key": "app.kubernetes.io/instance",
          "val": "cceaddon-npd"
        }
      ],
      "name": "cceaddon-npd",
      "namespace_name": "kube-system",
      "pods_num": 7,
      "status": "Running"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
