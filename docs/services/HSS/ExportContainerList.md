# ExportContainerList

创建容器导出任务。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/container/export-task`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --export_size
    optional    integer    query    **参数解释**:
    导出条数
    **约束限制**:
    不涉及
    **取值范围**:
    取值1-100000
    **默认取值**:
    100000
  --export_headers.[N].[N]
    required    array<string>    body    **参数解释**:
    表头信息，列表包含两个元素：第一个元素为该列数据的key，第二个元素为该列的表头名称。
    **约束限制**:
    不涉及
    **取值范围**:
    合法的key值及其对应的表头名称（表头名称可自定义）
      - container_id：容器id
      - container_name：容器名称
      - image_name：镜像名称
      - pod_name：所属POD
      - cluster_name：所属集群
      - cluster_type：集群类型
      - status：状态
      - risky：是否有安全风险
      - low_risk：低危风险
      - medium_risk：中危风险
      - high_risk：高危风险
      - fatal_risk：致命风险
      - create_time：创建时间
      - restart_count：重启次数
      - cpu_limit：CPU限制
      - memory_limit：内存限制
    
    **默认取值**:
    不涉及
  --cluster_container
    optional    boolean    body    **参数解释**:
    是否是集群内的容器。只导出集群内容器时，设置此参数值为true。只导出非集群容器时，设置此参数为false。
    **约束限制**:
    不涉及
    **取值范围**:
    true或者false。
    **默认取值**:
    不涉及
  --cluster_name
    optional    string    body    **参数解释**:
    所属集群名称。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-255。
    **默认取值**:
    不涉及
  --cluster_type
    optional    string    body    **参数解释**:
    集群类型。
    **约束限制**:
    不涉及
    **取值范围**:
      - cce：CCE集群
      - ali：阿里云集群
      - tencent：腾讯云集群
      - azure：微软云集群
      - aws：亚马逊集群
      - self_built_hw：华为云自建集群
      - self_built_idc：IDC自建集群
    
    **默认取值**:
    不涉及
  --container_name
    optional    string    body    **参数解释**:
    容器名称。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-255。
    **默认取值**:
    不涉及
  --cpu_limit
    optional    string    body    **参数解释**:
    cpu限制。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64。以m为单位，例如100m。
    **默认取值**:
    不涉及
  --create_time.end_time
    optional    integer    body    筛选终止时间
  --create_time.start_time
    optional    integer    body    筛选起始时间
  --image_name
    optional    string    body    **参数解释**:
    镜像名称。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-255。
    **默认取值**:
    不涉及
  --memory_limit
    optional    string    body    **参数解释**:
    内存限制。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64。以Mi、Gi为单位，例如300Mi。
    **默认取值**:
    不涉及
  --pod_name
    optional    string    body    **参数解释**:
    所属Pod名称。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-512。
    **默认取值**:
    不涉及
  --risky
    optional    boolean    body    **参数解释**:
    是否有安全风险。只导出有安全风险容器时，设置此参数值为true。只导出无安全风险容器时，设置此参数为false。
    **约束限制**:
    不涉及
    **取值范围**:
    true或者false。
    **默认取值**:
    不涉及
  --status
    optional    string    body    **参数解释**:
    容器状态。
    **约束限制**:
    不涉及
    **取值范围**:
      - Running : 运行中
      - Waiting : 等待
      - Terminated : 终止
      - Isolated : 已隔离
      - Paused : 已暂停
    
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ExportContainerList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ExportContainerList --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cluster_container": true,
    "cluster_name": "default",
    "cluster_type": "cce",
    "container_name": "default",
    "cpu_limit": "100m",
    "create_time": {
      "end_time": 1721287544000,
      "start_time": 1721287534000
    },
    "export_headers": [
      {}
    ],
    "image_name": "default",
    "memory_limit": "300Mi",
    "pod_name": "default",
    "risky": true,
    "status": "Running"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "export_size": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ExportContainerList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    导出任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "test"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
