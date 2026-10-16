# CreateFeedback

创建举报反馈

- 云服务：OSM（OSM）
- 接口版本：v2
- 请求方式：`POST /v2/servicerequest/feedbacks`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --contacts.id_files.[N]
    required    array<string>    body    身份证明附件列表，至少1个，最多3个
  --contacts.id_type
    required    integer    body    身份。企业 10；个人 20；授权代理人 21；律师 22；知识产权所有人 23
  --contacts.mobile
    required    string    body    联系电话
  --contacts.name
    required    string    body    姓名或名称
  --content
    required    string    body    侵权详情说明或举报内容及说明
  --files.[N]
    required    array<string>    body    相关证明附件列表
  --title
    required    string    body    涉案的华为云产品或服务; 举报网址
  --type
    required    string    body    举报类型
  --contacts.address
    optional    string    body    地址
  --contacts.area
    optional    string    body    国家/地区
  --contacts.company_name
    optional    string    body    公司名称
  --contacts.mail
    optional    string    body    联系邮箱
  --contacts.other_way
    optional    string    body    其他联系方式
  --ip.ip_area
    optional    string    body    知识产权注册国家/地区
  --ip.ip_content
    optional    string    body    知识产权情况简述
  --ip.ip_number
    optional    string    body    商标注册号/专利申请号
  --ip.ip_type
    optional    string    body    知识产权类型,分：著作权-copyright、商标权-trademark、专利权-patent
```

## 请求示例

1. 执行 `hcloud OSM CreateFeedback --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OSM CreateFeedback --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "contacts": {
      "address": "value",
      "area": "value",
      "company_name": "value",
      "id_files": [
        {}
      ],
      "id_type": 1,
      "mail": "value",
      "mobile": "value",
      "name": "value",
      "other_way": "value"
    },
    "content": "value",
    "files": [
      {}
    ],
    "ip": {
      "ip_area": "value",
      "ip_content": "value",
      "ip_number": "value",
      "ip_type": "value"
    },
    "title": "value",
    "type": "value"
  }
}
```

```bash
hcloud OSM CreateFeedback --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码
  error_msg
    string    错误描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
