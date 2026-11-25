# CreateGlobalAssetScanTask

创建全局资产扫描任务。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/asset/assign-task`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category
    required    string    query    **参数解释**:
    资产类别
    **约束限制**:
    不涉及
    **取值范围**:
    - host：主机资产
    - container：容器资产
    - serverless：Serverless安全场景
    
    **默认取值**:
    host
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
  --all_hosts
    optional    boolean    body    **参数解释**:
    下发全部主机的扫描
    **约束限制**:
    不涉及
    **取值范围**:
    - true：扫描全部主机
    - false：不扫描全部主机
    
    **默认取值**:
    不涉及
  --host_ids.[N]
    optional    array<string>    body    **参数解释**:
    主机id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64
    **默认取值**:
    不涉及
  --server_group.[N]
    optional    array<string>    body    **参数解释**:
    主机组id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS CreateGlobalAssetScanTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS CreateGlobalAssetScanTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "all_hosts": "false",
    "host_ids": [
      {}
    ],
    "server_group": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS CreateGlobalAssetScanTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error
    string    **参数解释**
    失败原因
    **取值范围**
    字符长度1-256
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": "84b5266c14ae489fa6549827f032dc62-all_granted_eps processed 1 tasks successfully."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
