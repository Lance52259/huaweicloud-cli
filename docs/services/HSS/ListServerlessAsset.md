# ListServerlessAsset

查询Serverless资产列表--接口已废弃

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/serverless/asset`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category
    required    string    query    **参数解释**：
    资产维度
    **约束限制**：
    不涉及
    **取值范围**：
    - container: 容器维度
    - pod: pod实例维度
    **默认取值**：
    container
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
    optional    integer    query    **参数解释**：
    每页显示数量，默认10
    **约束限制**：
    不涉及
    **取值范围**：
    整数取值[10,200]
    **默认取值**：
    10
  --offset
    optional    integer    query    **参数解释**：
    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，默认0
    **约束限制**：
    不涉及
    **取值范围**：
    取值[0,2000000]
    **默认取值**：
    0
```

## 请求示例

1. 执行 `hcloud HSS ListServerlessAsset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListServerlessAsset --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ListServerlessAsset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    容器总数
    **取值范围**:
    取值0-2147483647
  data_list.[N].container_id
    string    **参数解释**:
    容器ID
    **取值范围**:
    字符长度0-255位
  data_list.[N].container_name
    string    **参数解释**:
    容器名称
    **取值范围**:
    字符长度0-255位
  data_list.[N].container_status
    string    **参数解释**:
    容器状态
    **取值范围**:
    - Running：运行中。
    - Terminated：终止。
    - Waiting：等待。
  data_list.[N].workload_id
    string    **参数解释**:
    负载id
    **取值范围**:
    字符长度0-255位
  data_list.[N].workload_name
    string    **参数解释**:
    负载名称
    **取值范围**:
    字符长度0-255位
  data_list.[N].workload_type
    string    **参数解释**:
    负载类型
    **取值范围**:
    字符长度0-255位
  data_list.[N].cluster_id
    string    **参数解释**:
    集群id
    **取值范围**:
    字符长度0-64位
  data_list.[N].cluster_name
    string    **参数解释**:
    所属集群
    **取值范围**:
    字符长度0-64位
  data_list.[N].namespace
    string    **参数解释**:
    命名空间
    **取值范围**:
    字符长度0-64位
  data_list.[N].pod_id
    string    **参数解释**:
    pod id
    **取值范围**:
    字符长度0-64位
  data_list.[N].pod_name
    string    **参数解释**:
    实例名称
    **取值范围**:
    字符长度0-255位
  data_list.[N].pod_ip
    string    **参数解释**:
    实例ip
    **取值范围**:
    字符长度0-255位
  data_list.[N].image_id
    string    **参数解释**:
    镜像id
    **取值范围**:
    字符长度0-255位
  data_list.[N].image_name
    string    **参数解释**:
    镜像名称
    **取值范围**:
    字符长度0-255位
  data_list.[N].create_time
    integer    **参数解释**:
    创建时间
    **取值范围**:
    取值0-4071095999000
  data_list.[N].labels
    string    **参数解释**:
    标签列表
    **取值范围**:
    字符长度0-255位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cluster_id": "23e024c5-0bd0-11f0-ab99-0255ac1001b3",
      "cluster_name": "hss-test-cluster",
      "container_id": "7b64a80a9b78cd0a2bab2c6ae79969faf028130f08bcab676bb06b850a6ed222",
      "container_name": "hss-test",
      "container_status": "Running",
      "create_time": 1761535684279,
      "image_id": "ee767c0a1695c44d159a2d144eece4511bb303c23fcacf324dcdbd33b117fa6d",
      "image_name": "hss-tomcat",
      "labels": "string",
      "namespace": "aaa",
      "pod_id": "f94a8937-0380-47b8-9425-24bce282941d",
      "pod_ip": "192.168.1.1",
      "pod_name": "image-sync-job-test",
      "workload_id": "6578swaqcd0a2basw82938swq8130f08bcabssw1qzwew",
      "workload_name": "hss-test",
      "workload_type": "deployment"
    }
  ],
  "total_num": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
