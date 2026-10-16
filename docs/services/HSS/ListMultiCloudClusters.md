# ListMultiCloudClusters

查询多云集群。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container/kubernetes/multi-cloud/clusters`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    optional    string    query    集群id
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

1. 执行 `hcloud HSS ListMultiCloudClusters --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListMultiCloudClusters --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ListMultiCloudClusters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    集群总数
  data_list.[N].cluster_id
    string    集群id
  data_list.[N].cluster_name
    string    集群名称
  data_list.[N].provider
    string    集群服务商
  data_list.[N].server
    string    集群apiserver地址
  data_list.[N].image_repo
    string    镜像仓地址
  data_list.[N].status
    string    **参数解释**
    anp-agent的连接状态
    **取值范围**
      - not_connect：未连接。
      - connect_success：连接成功。
      - connect_fail：连接失败。
      - connect_disruption：连接中断。
  data_list.[N].version
    string    anp-agent的版本
  data_list.[N].current_expiration_date
    integer    当前有效期结束时间
  data_list.[N].certificate_expiration_date
    integer    证书有效期结束时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "certificate_expiration_date": 1814080859608,
      "cluster_id": "b075094b-d21a-499a-9006-624089c94402",
      "cluster_name": "ywk-55555",
      "current_expiration_date": 1814080859608,
      "image_repo": "swr.cn-north-7.myhuaweicloud.com",
      "provider": "self_built_hw",
      "server": "https://lb.kubesphere.local:6443",
      "status": "not_connect",
      "version": "0.0.2"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
