# CreateImageServer

创建镜像实例。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/image-servers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Service-Transaction-Id
    optional    string    header    CBC接口回调时，请求头里带上的业务ID。
  --X-Linked-Id
    optional    string    header    交易组件调用时下发的关联ID。
  --authorize_accounts.[N].account
    required    string    body    用户(组)。
  --authorize_accounts.[N].account_type
    required    string    body    用户类型：
    * `USER` - 用户
    * `USER_GROUP` - 用户组
  --image_ref.id
    required    string    body    镜像源的唯一标识。
  --image_ref.image_type
    required    string    body    镜像源的镜像类型:
    * `gold` - 云市场镜像
    * `public` - 公共镜像
    * `private` - 私有镜像
    * `shared` - 共享镜像
    * `other` - 其他
  --name
    required    string    body    镜像实例名称，名称需满足如下规则:
    1. 由中文，英文大小写，数字，_-组成，不能有空格
    2. 长度范围1~64个字符
  --product_id
    required    string    body    镜像实例产品套餐ID。
  --root_volume.size
    required    integer    body    磁盘容量，单位GB，数值约束为10的倍数。
    * `系统盘` minLength: 10，maxLength: 1024
    * `数据盘` minLength: 10，maxLength: 32768
  --root_volume.type
    required    string    body    磁盘类型，获取可用磁盘类型详见接口磁盘管理ListVolumeType。
    * `ESSD` - 极速型SSD
    * `SSD` - 超高IO
    * `GPSSD` - 通用型SSD
    * `SAS` - 高IO
    * `SATA` - 普通IO
  --subnet_id
    required    string    body    镜像实例网卡对应的子网唯一标识。
  --vpc_id
    required    string    body    镜像实例所属虚拟私有云唯一标识。
  --attach_apps.[N]
    optional    array<string>    body    云应用仓库软件唯一标识。
  --authorize_accounts.[N].domain
    optional    string    body    域名称。
  --availability_zone
    optional    string    body    镜像实例的可用区，空值表示随机选取可用区。
  --description
    optional    string    body    镜像实例描述。
  --enterprise_project_id
    optional    string    body    **⚠ : 此属性是预留字段，不需要传值，目前镜像产物默认属于default企业项目**
    镜像所属的企业项目ID，默认属于default企业项目。
    关于企业项目ID的获取及企业项目特性的详细信息，请参考“[企业中心总览](https://support.huaweicloud.com/zh-cn/usermanual-em/zh-cn_topic_0123692049.html)”。
  --extra_session_size
    optional    integer    body    需要付费的会话数，单位/个。
  --extra_session_type
    optional    string    body    付费会话类型
    * `GPU` - GPU规格会话
    * `CPU` - 普通CPU规格会话
  --flavor_id
    optional    string    body    规格ID。
  --image_ref.product_id
    optional    string    body    镜像源的产品ID，对于`gold`镜像类型，这个值是的必须项。
  --image_ref.spce_code
    optional    string    body    镜像源的规格编码，对于`gold`镜像类型，这个值是的必须项。
  --is_vdi
    optional    boolean    body    是否为vdi单会话模式。
  --ou_name
    optional    string    body    组织名称。
  --root_volume.cluster_id
    optional    string    body    云服务器系统盘对应的存储池的ID。
  --route_policy.cpu_threshold
    optional    integer    body    cpu使用率阈值，单位为%。
  --route_policy.max_session
    optional    integer    body    单台服务器最大的连接会话数。
  --route_policy.mem_threshold
    optional    integer    body    内存使用率阈值，单位为%。
  --scheduler_hints.dedicated_host_id
    optional    string    body    云办公主机id。
  --scheduler_hints.tenancy
    optional    string    body    类型。
  --tags.[N].key
    optional    string    body    键。最大长度128个unicode字符。
    1. 可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @
    2. 两头不能有空白字符
  --tags.[N].value
    optional    string    body    值。每个值最大长度255个unicode字符。
    1. 可用 UTF-8 格式表示的字母(包含中文、西班牙语、葡语等)、数字和空格，以及以下字符： _ . : = + - @
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp CreateImageServer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp CreateImageServer --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "attach_apps": [
      {}
    ],
    "authorize_accounts": [
      {
        "account": "zhangsan***@test.com",
        "account_type": "USER_GROUP",
        "domain": "siv.***.huawei.com"
      }
    ],
    "availability_zone": "cn-north-5a",
    "description": "流程开发应用镜像 Windows Server 2016",
    "enterprise_project_id": "0",
    "extra_session_size": 2,
    "extra_session_type": "CPU",
    "flavor_id": "c3.large.4",
    "image_ref": {
      "id": "1",
      "image_type": "private",
      "product_id": "00301-1238008-0--0",
      "spce_code": "78b3e72878a81a9b3bfd2b3c912c0f58"
    },
    "is_vdi": false,
    "name": "流程开发应用镜像",
    "ou_name": "wksappusers",
    "product_id": "966e942b-ca09-4edc-8de7-9be0ccc350e1",
    "root_volume": {
      "cluster_id": "c950ee97-587c-4f24-8a74-3367e3da570f",
      "size": 10,
      "type": "SSD"
    },
    "route_policy": {
      "cpu_threshold": 85,
      "max_session": 2,
      "mem_threshold": 85
    },
    "scheduler_hints": {
      "dedicated_host_id": "string",
      "tenancy": "string"
    },
    "subnet_id": "0ddf778f-c0fe-4717-9251-001caee7c95e",
    "tags": [
      {
        "key": "demo01",
        "value": "01"
      }
    ],
    "vpc_id": "6d611025-b2e1-4877-b237-5eb10d37d86a"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp CreateImageServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "697612196825268224"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
