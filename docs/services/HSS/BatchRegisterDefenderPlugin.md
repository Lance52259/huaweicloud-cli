# BatchRegisterDefenderPlugin

批量操作智能体卫士插件（安装/卸载），通过opt区分操作类型，异步下发指令

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/ai/defender/plugins/batch-operate`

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
  --instance_ids.[N]
    required    array<string>    body    **参数解释**:
    智能体实例ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --opt
    required    string    body    **参数解释**:
    操作类型
    **约束限制**:
    必填
    **取值范围**:
    - install：安装
    - uninstall：卸载
    
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS BatchRegisterDefenderPlugin --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS BatchRegisterDefenderPlugin --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "opt": "install"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS BatchRegisterDefenderPlugin --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    **参数解释**:
    任务ID
    **取值范围**:
    字符长度1-128位
  total_count
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2000000
  accepted_count
    integer    **参数解释**:
    接受数量
    **取值范围**:
    最小值0，最大值2000000
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "accepted_count": 8,
  "task_id": "28f61af50fc9452aa0ed5ea25c3cc3d3",
  "total_count": 10
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
