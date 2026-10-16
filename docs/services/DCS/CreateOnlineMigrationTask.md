# CreateOnlineMigrationTask

创建在线数据迁移任务。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/migration/instance`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud DCS CreateOnlineMigrationTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS CreateOnlineMigrationTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "security_group_id": "value",
    "subnet_id": "value",
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DCS CreateOnlineMigrationTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
