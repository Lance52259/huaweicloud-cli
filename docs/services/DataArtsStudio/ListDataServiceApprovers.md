# ListDataServiceApprovers

获取审批人列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/service/authorizeapply/approver`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --Dlm-Type
    optional    string    header    数据服务的版本类型，指定SHARED共享版或EXCLUSIVE专享版。
  --approver_name
    optional    string    query    审批人名字
  --page
    optional    integer    query    页码
  --size
    optional    integer    query    每页记录数
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio ListDataServiceApprovers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListDataServiceApprovers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "approver_name": "value",
    "page": 1,
    "size": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio ListDataServiceApprovers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_records
    string    总记录数
  size
    integer    单页记录数
  total_pages
    integer    总页数
  approvers.[N].id
    string    审核人ID
  approvers.[N].email
    string    邮箱
  approvers.[N].department
    string    部门
  approvers.[N].description
    string    描述信息
  approvers.[N].character
    string    角色
  approvers.[N].approver_name
    string    审核人名字
  approvers.[N].user_id
    string    用户ID
  approvers.[N].user_name
    string    用户名
  approvers.[N].phone_number
    string    电话号码
  approvers.[N].create_by
    string    创建人
  approvers.[N].create_time
    integer    创建时间
  approvers.[N].app_name
    string    APP名称
  approvers.[N].topic_urn
    string    主题URN
  approvers.[N].template_id
    string    模板ID
  approvers.[N].project_id
    string    项目ID
  approvers.[N].approver_type
    integer    审核人类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "approvers": [
    "string"
  ],
  "size": 2,
  "total_pages": 1,
  "total_records": "2"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
