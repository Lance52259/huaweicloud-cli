# UploadChart

上传模板

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`POST /v2/charts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --content
    required    file    formData    **参数解释：**
    模板包文件。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --parameters
    optional    string    formData    **参数解释：**
    上传模板的配置参数，示例如下："{\"override\":true,\"skip_lint\":true,\"source\":\"package\"}"。
    **约束限制：**
    不涉及
    **取值范围：**
    - skip_lint：是否验证上传的模板
    - override：是否覆盖已存在的模板
    - visible：模板是否可见
    
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud CCE UploadChart/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE UploadChart/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "content": "path/to/file",
    "parameters": "value"
  }
}
```

```bash
hcloud CCE UploadChart/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    **参数解释：**
    模板ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  name
    string    **参数解释：**
    模板名称
    **约束限制：**
    最长64个字符
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  values
    string    **参数解释：**
    模板值
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  translate
    string    **参数解释：**
    模板翻译资源
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  instruction
    string    **参数解释：**
    模板介绍
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  version
    string    **参数解释：**
    模板版本
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  description
    string    **参数解释：**
    模板描述
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  source
    string    **参数解释：**
    模板的来源
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  icon_url
    string    **参数解释：**
    模板的图标链接
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  public
    boolean    **参数解释：**
    是否公开模板
    **约束限制：**
    不涉及
    **取值范围：**
    - true：公开模板
    - false：不公开模板
    
    **默认取值：**
    false
  chart_url
    string    **参数解释：**
    模板的链接
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  create_at
    string    **参数解释：**
    创建时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  update_at
    string    **参数解释：**
    更新时间
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "chart_url": "neo4j-3.0.1.tgz",
  "create_at": "2021-05-08T08:53:13Z",
  "description": "DEPRECATED Neo4j is the world's leading graph database",
  "icon_url": "https://info.neo4j.com/rs/773-GON-065/images/neo4j_logo.png",
  "id": "e99a7e86-afdd-11eb-aca3-0255ac100b0e",
  "instruction": "README.md",
  "name": "neo4j",
  "public": false,
  "source": "",
  "translate": "",
  "update_at": "2021-05-08T08:53:13Z",
  "values": "{\"acceptLicenseAgreement\":\"no\",\"affinity\":{},\"authEnabled\":true,\"clusterDomain\":\"cluster.local\",\"core\":{\"initContainers\":[],\"numberOfServers\":3,\"persistentVolume\":{\"enabled\":true,\"mountPath\":\"/data\",\"size\":\"10Gi\"},\"sidecarContainers\":[]},\"defaultDatabase\":\"neo4j\",\"image\":\"neo4j\",\"imagePullPolicy\":\"IfNotPresent\",\"imageTag\":\"4.0.3-enterprise\",\"name\":\"neo4j\",\"nodeSelector\":{},\"podDisruptionBudget\":{},\"readReplica\":{\"autoscaling\":{\"enabled\":false,\"maxReplicas\":3,\"minReplicas\":1,\"targetAverageUtilization\":70},\"initContainers\":[],\"numberOfServers\":0,\"resources\":{},\"sidecarContainers\":[]},\"resources\":{},\"testImage\":\"markhneedham/k8s-kubectl\",\"testImageTag\":\"master\",\"tolerations\":[],\"useAPOC\":\"true\"}",
  "version": "3.0.1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
