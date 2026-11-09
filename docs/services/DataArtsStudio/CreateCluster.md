# CreateCluster

该API用于创建集群，该集群将会绑定用户指定的计算资源。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/migration/instances/{{instance_id}}/clusters`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --instance_id
    required    string    path    DataArts Studio实例ID。
  --charge_mode
    required    integer    body    集群的收费模式。只能设置为“1”，表示按照CU时收费。
  --cluster_name
    required    string    body    新建的集群名称，名称只能包含数字、英文字母和下划线，但不能是纯数字，且不能以下划线开头。长度限制：1~128个字符。
    说明：集群名称不区分大小写，系统会自动转换为小写。
  --flavor_id
    required    string    body    集群规格。
  --cidr_in_vpc
    optional    string    body    队列的虚拟私有云（VPC）的网段。建议使用网段：10.0.0.0/8~28，172.16.0.0/12~28，192.168.0.0/16~28。
  --description
    optional    string    body    集群的描述信息。
  --workspaces.[N]
    optional    array<string>    body    集群需要绑定的工作空间ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio CreateCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateCluster --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "charge_mode": 1,
    "cidr_in_vpc": "10.0.0.0/8",
    "cluster_name": "cluster1",
    "description": "test",
    "flavor_id": "26afb850-d3c9-42c1-81c0-583d1163e80f",
    "workspaces": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio CreateCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  is_success
    boolean    请求执行是否成功。"true"表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
  cluster_name
    string    新增集群的名称。
  job_id
    string    异步作业id，用于查询作业状态。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "cluster_name": "cluster1",
  "is_success": true,
  "job_id": "job_id",
  "message": ""
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DMR.00002",
  "error_msg": "参数错误。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
