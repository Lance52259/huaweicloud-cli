# ListAlertGroupsByCondition

查询告警组列表

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v1/projects/{{service_id}}/alert/group/users`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    服务id
  --group_id
    optional    string    body    告警组ID
  --group_ids.[N]
    optional    array<string>    body    告警组ID列表
  --page_num
    optional    integer    body    当前页数
  --page_size
    optional    integer    body    每页大小
  --test_service_id
    optional    string    body    服务ID
  --userIds.[N]
    optional    array<string>    body    用户ID列表
  --userName
    optional    string    body    用户名
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListAlertGroupsByCondition --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListAlertGroupsByCondition --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "group_id": "string",
    "group_ids": [
      {}
    ],
    "page_num": 0,
    "page_size": 0,
    "test_service_id": "string",
    "userIds": [
      {}
    ],
    "userName": "string"
  },
  "path": {
    "service_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListAlertGroupsByCondition --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alert_channel
    string    告警通道，{"email":"1","SMS":"1"}， 0=关闭，1=开通
  create_time
    string    创建时间
  create_user
    string    创建者
  domainId
    string    所属租户Id
  domainName
    string    所属租户名称
  emailAddress
    string    邮箱
  group_id
    string    告警组ID
  id
    string    UUID
  nickName
    string    用户昵称
  phoneNumber
    string    电话号码
  projectUser
    boolean    -
  remarks
    string    备注
  roleId
    string    角色id
  roleName
    string    角色名称
  test_service_id
    string    服务ID
  update_time
    string    修改时间
  update_user
    string    修改者
  userId
    string    用户Id，商用版与projectMan的identifier字段相同，内部版与id相同
  userName
    string    告警用户名
  userNum
    string    用户编号
  userType
    string    用户类型，1=内部用户；2=外部用户
  welinkNo
    string    welink/espace账号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"ok\",\n    \"result\": {\n        \"c812e7d0abc54275a3b779ec5c3c58ba\": [\n            {\n                \"id\": \"6feb1d2d8b7b44ae9d31485b0d2e5a4d\",\n                \"createUser\": \"echotest\",\n                \"createTime\": 1634871031000,\n                \"updateUser\": \"echotest\",\n                \"updateTime\": 1646212026000,\n                \"userName\": \"error4swe3e3err3d3r3e2e323e2好\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"1\",\n                \"nickName\": \"error4swe3e3err3d3r3e2e323e2好\",\n                \"domainId\": \"0c6fc7bcf700d48b0f1cc003218adbe0\",\n                \"domainName\": \"pass_devcloud_zwx573563_01\",\n                \"userId\": \"0c846366ac001f301f64c00364e7bc90\",\n                \"roleId\": \"7763be04-f0e7-4798-be2a-1ac883b16aaa\",\n                \"roleName\": \"Developer\",\n                \"projectUser\": true\n            },\n            {\n                \"id\": \"4738e264178c4326851e76649783c43b\",\n                \"createUser\": \"echotest\",\n                \"createTime\": 1634883970000,\n                \"updateUser\": \"echotest\",\n                \"updateTime\": 1634883970000,\n                \"userName\": \"PaaS_CloudTest_z00511172_01\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"1\",\n                \"domainId\": \"0bcafc588700d3780fe7c0041bdd7080\",\n                \"domainName\": \"PaaS_CloudTest_z00511172_01\",\n                \"userId\": \"0bcafc593080d5521f3dc00464399fa4\",\n                \"roleId\": \"7763be04-f0e7-4798-be2a-1ac883b16aaa\",\n                \"roleName\": \"Developer\",\n                \"projectUser\": true\n            },\n            {\n                \"id\": \"a6a408aa45a04013aa8864ab39106633\",\n                \"createUser\": \"echotest\",\n                \"createTime\": 1637736028000,\n                \"updateUser\": \"echotest\",\n                \"updateTime\": 1637736028000,\n                \"userName\": \"yangjianbin\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"1\",\n                \"domainId\": \"7b90e408636344328e44bf70bbae8351\",\n                \"domainName\": \"devcloud_devcloud_s00314720_01\",\n                \"userId\": \"a47295ba1ec44d4f9bcd93c33d5c795a\",\n                \"roleName\": \"项目参与者\",\n                \"projectUser\": false\n            },\n            {\n                \"id\": \"2559b3a30676475585dd40a584e59330\",\n                \"createUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"createTime\": 1625537942000,\n                \"updateUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"updateTime\": 1716274626000,\n                \"userName\": \"1_devcloud_devcloud_s00314720\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"\",\n                \"nickName\": \"1_devcloud_devcloud_s00314720\",\n                \"domainId\": \"7b90e408636344328e44bf70bbae8351\",\n                \"domainName\": \"devcloud_devcloud_s00314720_01\",\n                \"userId\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"roleId\": \"c4fe2f3c-5e38-4473-b410-9fb3c852f849,cbb33952-33dc-46cf-8711-c73cd78ff397\",\n                \"roleName\": \"Project manager,project_admin\",\n                \"projectUser\": true\n            }\n        ],\n        \"b6c321946f2940c3ab3687e981a4a5d2\": [\n            {\n                \"id\": \"2559b3a30676475585dd40a584e59330\",\n                \"createUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"createTime\": 1625537942000,\n                \"updateUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"updateTime\": 1716274626000,\n                \"userName\": \"1_devcloud_devcloud_s00314720\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"\",\n                \"nickName\": \"1_devcloud_devcloud_s00314720\",\n                \"domainId\": \"7b90e408636344328e44bf70bbae8351\",\n                \"domainName\": \"devcloud_devcloud_s00314720_01\",\n                \"userId\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"roleId\": \"c4fe2f3c-5e38-4473-b410-9fb3c852f849,cbb33952-33dc-46cf-8711-c73cd78ff397\",\n                \"roleName\": \"Project manager,project_admin\",\n                \"projectUser\": true\n            },\n            {\n                \"id\": \"4738e264178c4326851e76649783c43b\",\n                \"createUser\": \"echotest\",\n                \"createTime\": 1634883970000,\n                \"updateUser\": \"echotest\",\n                \"updateTime\": 1634883970000,\n                \"userName\": \"PaaS_CloudTest_z00511172_01\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"1\",\n                \"domainId\": \"0bcafc588700d3780fe7c0041bdd7080\",\n                \"domainName\": \"PaaS_CloudTest_z00511172_01\",\n                \"userId\": \"0bcafc593080d5521f3dc00464399fa4\",\n                \"roleId\": \"7763be04-f0e7-4798-be2a-1ac883b16aaa\",\n                \"roleName\": \"Developer\",\n                \"projectUser\": true\n            }\n        ],\n        \"da670b05f6f34f20a481005b05686a83\": [\n            {\n                \"id\": \"2559b3a30676475585dd40a584e59330\",\n                \"createUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"createTime\": 1625537942000,\n                \"updateUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"updateTime\": 1716274626000,\n                \"userName\": \"1_devcloud_devcloud_s00314720\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"\",\n                \"nickName\": \"1_devcloud_devcloud_s00314720\",\n                \"domainId\": \"7b90e408636344328e44bf70bbae8351\",\n                \"domainName\": \"devcloud_devcloud_s00314720_01\",\n                \"userId\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"roleId\": \"c4fe2f3c-5e38-4473-b410-9fb3c852f849,cbb33952-33dc-46cf-8711-c73cd78ff397\",\n                \"roleName\": \"Project manager,project_admin\",\n                \"projectUser\": true\n            }\n        ],\n        \"ff71688b9112405f9908bc9faf5f0780\": [\n            {\n                \"id\": \"2559b3a30676475585dd40a584e59330\",\n                \"createUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"createTime\": 1625537942000,\n                \"updateUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"updateTime\": 1716274626000,\n                \"userName\": \"1_devcloud_devcloud_s00314720\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"\",\n                \"nickName\": \"1_devcloud_devcloud_s00314720\",\n                \"domainId\": \"7b90e408636344328e44bf70bbae8351\",\n                \"domainName\": \"devcloud_devcloud_s00314720_01\",\n                \"userId\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"roleId\": \"c4fe2f3c-5e38-4473-b410-9fb3c852f849,cbb33952-33dc-46cf-8711-c73cd78ff397\",\n                \"roleName\": \"Project manager,project_admin\",\n                \"projectUser\": true\n            },\n            {\n                \"id\": \"6feb1d2d8b7b44ae9d31485b0d2e5a4d\",\n                \"createUser\": \"echotest\",\n                \"createTime\": 1634871031000,\n                \"updateUser\": \"echotest\",\n                \"updateTime\": 1646212026000,\n                \"userName\": \"error4swe3e3err3d3r3e2e323e2好\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"1\",\n                \"nickName\": \"error4swe3e3err3d3r3e2e323e2好\",\n                \"domainId\": \"0c6fc7bcf700d48b0f1cc003218adbe0\",\n                \"domainName\": \"pass_devcloud_zwx573563_01\",\n                \"userId\": \"0c846366ac001f301f64c00364e7bc90\",\n                \"roleId\": \"7763be04-f0e7-4798-be2a-1ac883b16aaa\",\n                \"roleName\": \"Developer\",\n                \"projectUser\": true\n            },\n            {\n                \"id\": \"a6a408aa45a04013aa8864ab39106633\",\n                \"createUser\": \"echotest\",\n                \"createTime\": 1637736028000,\n                \"updateUser\": \"echotest\",\n                \"updateTime\": 1637736028000,\n                \"userName\": \"yangjianbin\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"1\",\n                \"domainId\": \"7b90e408636344328e44bf70bbae8351\",\n                \"domainName\": \"devcloud_devcloud_s00314720_01\",\n                \"userId\": \"a47295ba1ec44d4f9bcd93c33d5c795a\",\n                \"roleName\": \"项目参与者\",\n                \"projectUser\": false\n            },\n            {\n                \"id\": \"4738e264178c4326851e76649783c43b\",\n                \"createUser\": \"echotest\",\n                \"createTime\": 1634883970000,\n                \"updateUser\": \"echotest\",\n                \"updateTime\": 1634883970000,\n                \"userName\": \"PaaS_CloudTest_z00511172_01\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"1\",\n                \"domainId\": \"0bcafc588700d3780fe7c0041bdd7080\",\n                \"domainName\": \"PaaS_CloudTest_z00511172_01\",\n                \"userId\": \"0bcafc593080d5521f3dc00464399fa4\",\n                \"roleId\": \"7763be04-f0e7-4798-be2a-1ac883b16aaa\",\n                \"roleName\": \"Developer\",\n                \"projectUser\": true\n            }\n        ],\n        \"8ce0da38db454e5a96427a0a5b0c1463\": [\n            {\n                \"id\": \"6feb1d2d8b7b44ae9d31485b0d2e5a4d\",\n                \"createUser\": \"echotest\",\n                \"createTime\": 1634871031000,\n                \"updateUser\": \"echotest\",\n                \"updateTime\": 1646212026000,\n                \"userName\": \"error4swe3e3err3d3r3e2e323e2好\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"1\",\n                \"nickName\": \"error4swe3e3err3d3r3e2e323e2好\",\n                \"domainId\": \"0c6fc7bcf700d48b0f1cc003218adbe0\",\n                \"domainName\": \"pass_devcloud_zwx573563_01\",\n                \"userId\": \"0c846366ac001f301f64c00364e7bc90\",\n                \"roleId\": \"7763be04-f0e7-4798-be2a-1ac883b16aaa\",\n                \"roleName\": \"Developer\",\n                \"projectUser\": true\n            }\n        ],\n        \"e2ca2d3b688a469da0f74af46f8dd6f6\": [\n            {\n                \"id\": \"a6a408aa45a04013aa8864ab39106633\",\n                \"createUser\": \"echotest\",\n                \"createTime\": 1637736028000,\n                \"updateUser\": \"echotest\",\n                \"updateTime\": 1637736028000,\n                \"userName\": \"yangjianbin\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"1\",\n                \"domainId\": \"7b90e408636344328e44bf70bbae8351\",\n                \"domainName\": \"devcloud_devcloud_s00314720_01\",\n                \"userId\": \"a47295ba1ec44d4f9bcd93c33d5c795a\",\n                \"roleName\": \"项目参与者\",\n                \"projectUser\": false\n            },\n            {\n                \"id\": \"4738e264178c4326851e76649783c43b\",\n                \"createUser\": \"echotest\",\n                \"createTime\": 1634883970000,\n                \"updateUser\": \"echotest\",\n                \"updateTime\": 1634883970000,\n                \"userName\": \"PaaS_CloudTest_z00511172_01\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"1\",\n                \"domainId\": \"0bcafc588700d3780fe7c0041bdd7080\",\n                \"domainName\": \"PaaS_CloudTest_z00511172_01\",\n                \"userId\": \"0bcafc593080d5521f3dc00464399fa4\",\n                \"roleId\": \"7763be04-f0e7-4798-be2a-1ac883b16aaa\",\n                \"roleName\": \"Developer\",\n                \"projectUser\": true\n            },\n            {\n                \"id\": \"6feb1d2d8b7b44ae9d31485b0d2e5a4d\",\n                \"createUser\": \"echotest\",\n                \"createTime\": 1634871031000,\n                \"updateUser\": \"echotest\",\n                \"updateTime\": 1646212026000,\n                \"userName\": \"error4swe3e3err3d3r3e2e323e2好\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"1\",\n                \"nickName\": \"error4swe3e3err3d3r3e2e323e2好\",\n                \"domainId\": \"0c6fc7bcf700d48b0f1cc003218adbe0\",\n                \"domainName\": \"pass_devcloud_zwx573563_01\",\n                \"userId\": \"0c846366ac001f301f64c00364e7bc90\",\n                \"roleId\": \"7763be04-f0e7-4798-be2a-1ac883b16aaa\",\n                \"roleName\": \"Developer\",\n                \"projectUser\": true\n            },\n            {\n                \"id\": \"2559b3a30676475585dd40a584e59330\",\n                \"createUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"createTime\": 1625537942000,\n                \"updateUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"updateTime\": 1716274626000,\n                \"userName\": \"1_devcloud_devcloud_s00314720\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"\",\n                \"nickName\": \"1_devcloud_devcloud_s00314720\",\n                \"domainId\": \"7b90e408636344328e44bf70bbae8351\",\n                \"domainName\": \"devcloud_devcloud_s00314720_01\",\n                \"userId\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"roleId\": \"c4fe2f3c-5e38-4473-b410-9fb3c852f849,cbb33952-33dc-46cf-8711-c73cd78ff397\",\n                \"roleName\": \"Project manager,project_admin\",\n                \"projectUser\": true\n            }\n        ],\n        \"627e974ae1d24c568a1f767c5b3be151\": [\n            {\n                \"id\": \"6feb1d2d8b7b44ae9d31485b0d2e5a4d\",\n                \"createUser\": \"echotest\",\n                \"createTime\": 1634871031000,\n                \"updateUser\": \"echotest\",\n                \"updateTime\": 1646212026000,\n                \"userName\": \"error4swe3e3err3d3r3e2e323e2好\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"1\",\n                \"nickName\": \"error4swe3e3err3d3r3e2e323e2好\",\n                \"domainId\": \"0c6fc7bcf700d48b0f1cc003218adbe0\",\n                \"domainName\": \"pass_devcloud_zwx573563_01\",\n                \"userId\": \"0c846366ac001f301f64c00364e7bc90\",\n                \"roleId\": \"7763be04-f0e7-4798-be2a-1ac883b16aaa\",\n                \"roleName\": \"Developer\",\n                \"projectUser\": true\n            },\n            {\n                \"id\": \"4738e264178c4326851e76649783c43b\",\n                \"createUser\": \"echotest\",\n                \"createTime\": 1634883970000,\n                \"updateUser\": \"echotest\",\n                \"updateTime\": 1634883970000,\n                \"userName\": \"PaaS_CloudTest_z00511172_01\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"1\",\n                \"domainId\": \"0bcafc588700d3780fe7c0041bdd7080\",\n                \"domainName\": \"PaaS_CloudTest_z00511172_01\",\n                \"userId\": \"0bcafc593080d5521f3dc00464399fa4\",\n                \"roleId\": \"7763be04-f0e7-4798-be2a-1ac883b16aaa\",\n                \"roleName\": \"Developer\",\n                \"projectUser\": true\n            },\n            {\n                \"id\": \"a6a408aa45a04013aa8864ab39106633\",\n                \"createUser\": \"echotest\",\n                \"createTime\": 1637736028000,\n                \"updateUser\": \"echotest\",\n                \"updateTime\": 1637736028000,\n                \"userName\": \"yangjianbin\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"1\",\n                \"domainId\": \"7b90e408636344328e44bf70bbae8351\",\n                \"domainName\": \"devcloud_devcloud_s00314720_01\",\n                \"userId\": \"a47295ba1ec44d4f9bcd93c33d5c795a\",\n                \"roleName\": \"项目参与者\",\n                \"projectUser\": false\n            }\n        ],\n        \"f6d58784987c4be59251ab87bfc9c2fe\": [\n            {\n                \"id\": \"2559b3a30676475585dd40a584e59330\",\n                \"createUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"createTime\": 1625537942000,\n                \"updateUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"updateTime\": 1716274626000,\n                \"userName\": \"1_devcloud_devcloud_s00314720\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"\",\n                \"nickName\": \"1_devcloud_devcloud_s00314720\",\n                \"domainId\": \"7b90e408636344328e44bf70bbae8351\",\n                \"domainName\": \"devcloud_devcloud_s00314720_01\",\n                \"userId\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"roleId\": \"c4fe2f3c-5e38-4473-b410-9fb3c852f849,cbb33952-33dc-46cf-8711-c73cd78ff397\",\n                \"roleName\": \"Project manager,project_admin\",\n                \"projectUser\": true\n            }\n        ],\n        \"2caa197d43064bff8c37c10def55406f\": [\n            {\n                \"id\": \"4738e264178c4326851e76649783c43b\",\n                \"createUser\": \"echotest\",\n                \"createTime\": 1634883970000,\n                \"updateUser\": \"echotest\",\n                \"updateTime\": 1634883970000,\n                \"userName\": \"PaaS_CloudTest_z00511172_01\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"1\",\n                \"domainId\": \"0bcafc588700d3780fe7c0041bdd7080\",\n                \"domainName\": \"PaaS_CloudTest_z00511172_01\",\n                \"userId\": \"0bcafc593080d5521f3dc00464399fa4\",\n                \"roleId\": \"7763be04-f0e7-4798-be2a-1ac883b16aaa\",\n                \"roleName\": \"Developer\",\n                \"projectUser\": true\n            },\n            {\n                \"id\": \"6feb1d2d8b7b44ae9d31485b0d2e5a4d\",\n                \"createUser\": \"echotest\",\n                \"createTime\": 1634871031000,\n                \"updateUser\": \"echotest\",\n                \"updateTime\": 1646212026000,\n                \"userName\": \"error4swe3e3err3d3r3e2e323e2好\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"1\",\n                \"nickName\": \"error4swe3e3err3d3r3e2e323e2好\",\n                \"domainId\": \"0c6fc7bcf700d48b0f1cc003218adbe0\",\n                \"domainName\": \"pass_devcloud_zwx573563_01\",\n                \"userId\": \"0c846366ac001f301f64c00364e7bc90\",\n                \"roleId\": \"7763be04-f0e7-4798-be2a-1ac883b16aaa\",\n                \"roleName\": \"Developer\",\n                \"projectUser\": true\n            },\n            {\n                \"id\": \"a6a408aa45a04013aa8864ab39106633\",\n                \"createUser\": \"echotest\",\n                \"createTime\": 1637736028000,\n                \"updateUser\": \"echotest\",\n                \"updateTime\": 1637736028000,\n                \"userName\": \"yangjianbin\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"1\",\n                \"domainId\": \"7b90e408636344328e44bf70bbae8351\",\n                \"domainName\": \"devcloud_devcloud_s00314720_01\",\n                \"userId\": \"a47295ba1ec44d4f9bcd93c33d5c795a\",\n                \"roleName\": \"项目参与者\",\n                \"projectUser\": false\n            }\n        ],\n        \"632492d0e03b4313ad95a080eb8f37b7\": [\n            {\n                \"id\": \"6feb1d2d8b7b44ae9d31485b0d2e5a4d\",\n                \"createUser\": \"echotest\",\n                \"createTime\": 1634871031000,\n                \"updateUser\": \"echotest\",\n                \"updateTime\": 1646212026000,\n                \"userName\": \"error4swe3e3err3d3r3e2e323e2好\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"1\",\n                \"nickName\": \"error4swe3e3err3d3r3e2e323e2好\",\n                \"domainId\": \"0c6fc7bcf700d48b0f1cc003218adbe0\",\n                \"domainName\": \"pass_devcloud_zwx573563_01\",\n                \"userId\": \"0c846366ac001f301f64c00364e7bc90\",\n                \"roleId\": \"7763be04-f0e7-4798-be2a-1ac883b16aaa\",\n                \"roleName\": \"Developer\",\n                \"projectUser\": true\n            },\n            {\n                \"id\": \"2559b3a30676475585dd40a584e59330\",\n                \"createUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"createTime\": 1625537942000,\n                \"updateUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"updateTime\": 1716274626000,\n                \"userName\": \"1_devcloud_devcloud_s00314720\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"\",\n                \"nickName\": \"1_devcloud_devcloud_s00314720\",\n                \"domainId\": \"7b90e408636344328e44bf70bbae8351\",\n                \"domainName\": \"devcloud_devcloud_s00314720_01\",\n                \"userId\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"roleId\": \"c4fe2f3c-5e38-4473-b410-9fb3c852f849,cbb33952-33dc-46cf-8711-c73cd78ff397\",\n                \"roleName\": \"Project manager,project_admin\",\n                \"projectUser\": true\n            },\n            {\n                \"id\": \"a6a408aa45a04013aa8864ab39106633\",\n                \"createUser\": \"echotest\",\n                \"createTime\": 1637736028000,\n                \"updateUser\": \"echotest\",\n                \"updateTime\": 1637736028000,\n                \"userName\": \"yangjianbin\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"1\",\n                \"domainId\": \"7b90e408636344328e44bf70bbae8351\",\n                \"domainName\": \"devcloud_devcloud_s00314720_01\",\n                \"userId\": \"a47295ba1ec44d4f9bcd93c33d5c795a\",\n                \"roleName\": \"项目参与者\",\n                \"projectUser\": false\n            },\n            {\n                \"id\": \"4738e264178c4326851e76649783c43b\",\n                \"createUser\": \"echotest\",\n                \"createTime\": 1634883970000,\n                \"updateUser\": \"echotest\",\n                \"updateTime\": 1634883970000,\n                \"userName\": \"PaaS_CloudTest_z00511172_01\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"userType\": \"1\",\n                \"domainId\": \"0bcafc588700d3780fe7c0041bdd7080\",\n                \"domainName\": \"PaaS_CloudTest_z00511172_01\",\n                \"userId\": \"0bcafc593080d5521f3dc00464399fa4\",\n                \"roleId\": \"7763be04-f0e7-4798-be2a-1ac883b16aaa\",\n                \"roleName\": \"Developer\",\n                \"projectUser\": true\n            }\n        ]\n    }\n}"
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
