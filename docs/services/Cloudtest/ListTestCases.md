# ListTestCases

查询用例列表

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/testcases/batch-query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    body    每页显示的条目数量，最大支持200条
  --offset
    required    integer    body    起始偏移量，表示从此偏移量开始查询，offset大于等于0，小于等于100000
  --execution_type_id
    optional    integer    body    用例测试执行方式ID
  --version_id
    optional    string    body    分支/测试计划ID，长度11-34位字符（字母和数字）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListTestCases --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListTestCases --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "execution_type_id": 0,
    "limit": 10,
    "offset": 1,
    "version_id": "005t8asecn21da"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListTestCases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  values.[N].name
    string    用例名称
  values.[N].owner.id
    string    ID
  values.[N].owner.name
    string    名称
  values.[N].status.id
    string    ID
  values.[N].status.name
    string    名称
  values.[N].result.id
    string    ID
  values.[N].result.name
    string    名称
  values.[N].module.id
    string    ID
  values.[N].module.name
    string    名称
  values.[N].iteration.id
    string    ID
  values.[N].iteration.name
    string    名称
  values.[N].id
    string    用例ID
  values.[N].number
    string    用例编号
  values.[N].description
    string    用例描述
  values.[N].rank_id
    string    用例等级
  values.[N].project_id
    string    项目ID
  values.[N].execution_type.id
    string    ID
  values.[N].execution_type.name
    string    名称
  values.[N].test_type.id
    integer    数据库存储数字
  values.[N].test_type.name
    string    页面显示值
  values.[N].create_info.time
    string    创建时间
  values.[N].create_info.timestamp
    integer    创建时间时间戳
  values.[N].create_info.user_id
    string    用户ID
  values.[N].create_info.user_name
    string    用户名称
  values.[N].execute_info.time
    string    执行开始时间
  values.[N].execute_info.timestamp
    integer    执行开始时间时间戳
  values.[N].execute_info.duration
    string    执行时长
  values.[N].execute_info.user_id
    string    用户ID
  values.[N].execute_info.user_name
    string    用户名称
  values.[N].execute_info.execute_times
    integer    执行次数
  values.[N].associate_issue_info.associate
    boolean    是否已关联
  values.[N].associate_issue_info.issue_id
    string    需求ID
  values.[N].associate_issue_info.tracker_id
    string    需求类型
  values.[N].associate_issue_info.board_id
    string    工作项层级ID
  values.[N].associate_issue_info.tracker_name
    string    需求类型名称
  values.[N].associate_defect_info.associate
    boolean    是否已关联
  values.[N].associate_defect_info.associate_count
    integer    关联缺陷数
  total
    integer    用例总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 1,
  "values": [
    {
      "associate_defect_info": {
        "associate": true,
        "associate_count": 1
      },
      "associate_issue_info": {
        "associate": true,
        "board_id": "443ef10e6c954b00a24ed6ce6864854a",
        "issue_id": "4654022505049243648",
        "tracker_id": "1",
        "tracker_name": "IR"
      },
      "create_info": {
        "time": "2021-11-06 00:00:01",
        "timestamp": 1660617231016,
        "user_id": "efdb403066474ab08836b9eeaaa23bca",
        "user_name": "测试Tester"
      },
      "description": "用例描述",
      "execute_info": {
        "duration": "00:00:10",
        "execute_times": 1,
        "time": "2021-11-06 12:00:00",
        "timestamp": 1660617231016,
        "user_id": "efdb403066474ab08836b9eeaaa23bca",
        "user_name": "测试Tester"
      },
      "execution_type": {
        "id": "id",
        "name": "name"
      },
      "id": "001rv8lk4he",
      "iteration": {
        "id": "id",
        "name": "name"
      },
      "module": {
        "id": "id",
        "name": "name"
      },
      "name": "测试用例",
      "number": "10010",
      "owner": {
        "id": "id",
        "name": "name"
      },
      "project_id": "7672757",
      "rank_id": "2",
      "result": {
        "id": "id",
        "name": "name"
      },
      "status": {
        "id": "id",
        "name": "name"
      },
      "test_type": {
        "id": 1,
        "name": "显示值"
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
