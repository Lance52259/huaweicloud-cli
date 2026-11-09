# CreateOnlineMigrationTask

创建在线数据迁移任务。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/migration/instance`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    在线迁移任务名称。
  --security_group_id
    required    string    body    指定实例所属的安全组。
    安全组用来实现安全组内和组间虚拟机的访问控制，加强虚拟机的安全保护。您可以在安全组中定义各种访问规则，当虚拟机加入该安全组后，即受到这些访问规则的保护。
    
    
    获取方法如下：
    - 方法1：登录虚拟私有云服务的控制台界面，访问控制安全组选项下可以对安全组进行创建和配置,并获取安全组ID。
    
    - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考[查询安全组列表](https://support.huaweicloud.com/api-vpc/vpc_apiv3_0012.html)。
  --subnet_id
    required    string    body    子网的网络ID。
    
    获取方法如下：
    - 方法1：登录虚拟私有云服务的控制台界面，单击VPC下的子网，进入子网详情页面，查找网络ID。
    
    - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考[查询子网列表](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)。
  --vpc_id
    required    string    body    虚拟私有云ID。
    
    
    获取方法如下：
    - 方法1：登录虚拟私有云服务的控制台界面，在虚拟私有云的详情页面查找VPC ID。
    
    - 方法2：通过虚拟私有云服务的API接口查询，具体操作可参考[查询VPC列表](https://support.huaweicloud.com/api-vpc/vpc_apiv3_0003.html)。
  --description
    optional    string    body    在线迁移任务描述。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DCS CreateOnlineMigrationTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS CreateOnlineMigrationTask --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "name": "dcs-migration-nbxm",
    "security_group_id": "9df96622-24b7-4813-84b8-ab74552a21d7",
    "subnet_id": "ef6b7886-f595-485e-ad5d-b6d9e0e7bee1",
    "vpc_id": "3e76a735-9d03-4da4-af5e-79bee4ad1998"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DCS CreateOnlineMigrationTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instance_id
    string    在线迁移任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instance_id": "b21989ec-2889-4b8e-99db-19c073425ec2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
