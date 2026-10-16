# SearchDevices

#### 接口说明

应用服务器使用SQL语句调用该接口，灵活的搜索所需要的设备资源列表

#### 限制

- 仅**标准版实例、企业版实例**支持该接口调用，基础版不支持。
- 单账号调用该接口的 TPS 限制最大为1/S(每秒1次请求数)

#### 类SQL语法使用说明

类SQL语句有select、from、where(可选)、order by(可选)、limit子句(可选)组成，长度限制为400个字符。子句里的内容大小写敏感，SQL语句的关键字大小写不敏感。

示例：

```
select * from device where device_id = 'as********' limit 0,5
```

##### SELECT子句

```
select [field]/[count(*)/count(1)] from device
```

其中field为需要获取的字段，请参考响应参数字段名称，也可填*，获取所有字段。

如果需要统计搜索的设备个数，请填count(*)或者count(1).

##### FROM子句

```
from device
```

from后为要查询的资源名，当前支持"device"

##### WHERE子句(可选)

```
WHERE [condition1] AND [condition2]
```

最多支持5个condition，不支持嵌套；支持的检索字段请参见下面的**搜索条件字段说明**和**支持的运算符**章节

连接词支持AND、OR，优先级参考标准SQL语法，默认AND优先级高于OR。

##### LIMIT子句(可选)

```
limit [offset,] rows
```

offset标识搜索的偏移量，rows标识返回搜索结果的最大行数，例如：

- limit n ;示例(select * from device limit 10)

  最大返回n条结果数据
  
- limit m,n; 示例(select * from device limit 20,10) 
  搜索偏移量为m，最大返回n条结果数据

###### 限制

 offset 最大 500， rows最大50，如果不填写limit子句，默认为limit 10

##### ORDER BY子句(可选)

用于实现自定义排序，当前支持自定义排序的字段为："marker"。

```
order by marker [asc]/[desc]
```

子句不填写时默认逻辑为随机排序

#### 搜索条件字段说明

| 字段名      | 类型   | 说明             | 取值范围                                                     |
| :---------- | :----- | :--------------- | :----------------------------------------------------------- |
| app_id      | string | 资源空间ID       | 长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。 |
| device_id   | string | 设备ID           | 长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。 |
| gateway_id  | string | 网关ID           | 长度不超过128，只允许字母、数字、下划线（_）、连接符（-）的组合。 |
| product_id  | string | 设备关联的产品ID | 长度不超过36，只允许字母、数字、下划线（_）、连接符（-）的组合。 |
| device_name | string | 设备名称         | 长度不超过256，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合符。 |
| node_id     | string | 设备标识码       | 长度不超过64，只允许字母、数字、下划线（_）、连接符（-）的组合 |
| status      | string | 设备的状态       | ONLINE(在线)、OFFLINE(离线)、ABNORMAL(异常)、INACTIVE(未激活)、FROZEN(冻结) |
| node_type   | string | 设备节点类型     | GATEWAY(直连设备或网关)、ENDPOINT(非直连设备)                |
| tag_key     | string | 标签键           | 长度不超过64，只允许中文、字母、数字、以及_.-等字符的组合。  |
| tag_value   | string | 标签值           | 长度不超过128，只允许中文、字母、数字、以及_.-等字符的组合。 |
| sw_version  | string | 软件版本         | 长度不超过64，只允许字母、数字、下划线（_）、连接符（-）、英文点(.)的组合。 |
| fw_version  | string | 固件版本         | 长度不超过64，只允许字母、数字、下划线（_）、连接符（-）、英文点(.)的组合。 |
| group_id    | string | 群组Id           | 长度不超过36，十六进制字符串和连接符（-）的组合              |
| create_time | string | 设备注册时间     | 格式：yyyy-MM-dd'T'HH:mm:ss.SSS'Z'，如：2015-06-06T12:10:10.000Z |
| marker      | string | 结果记录ID       | 长度为24的十六进制字符串，如ffffffffffffffffffffffff         |

#### 支持的运算符

| 运算符  | 支持的字段                               |
| ------- | ---------------------------------------- |
| =       | 所有                                     |
| !=      | 所有                                     |
| >       | create_time、marker                      |
| <       | create_time、marker                      |
| like    | device_name、node_id、tag_key、tag_value |
| in      | 除tag_key、tag_value以外字段             |
| not  in | 除tag_key、tag_value以外字段             |

#### SQL 限制

- like: 只支持前缀匹配，不支持后缀匹配或者通配符匹配。前缀匹配不得少于4个字符，且不能包含任何特殊字符(只允许中文、字母、数字、下划线（_）、连接符（-）). 前缀后必须跟上"%"结尾。
- 不支持除了count(*)/count(1)以外的其他任何函数。
- 不支持其他SQL用法，如嵌套SQL、union、join、别名(Alias)等用法
- SQL长度限制为400个字符，单个请求条件最大支持5个。
- 不支持"null"和空字符串等条件值匹配

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`POST /v5/iot/{{project_id}}/search/query-devices`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID
  --sql
    required    string    body    搜索sql语句，具体使用方法见类SQL语法使用说明章节
```

## 请求示例

```bash
hcloud IoTDA SearchDevices --cli-profile=profileName --project_id=value --sql=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  devices.[N].app_id
    string    资源空间ID。
  devices.[N].app_name
    string    资源空间名称。
  devices.[N].device_id
    string    设备ID，用于唯一标识一个设备。在注册设备时直接指定，或者由物联网平台分配获得。由物联网平台分配时，生成规则为"product_id" + "_" + "node_id"拼接而成。
  devices.[N].node_id
    string    设备标识码，通常使用IMEI、MAC地址或Serial No作为node_id。
  devices.[N].gateway_id
    string    网关ID，用于标识设备所属的父设备，即父设备的设备ID。当设备是直连设备时，gateway_id与设备的device_id一致。当设备是非直连设备时，gateway_id为设备所关联的父设备的device_id。
  devices.[N].device_name
    string    设备名称。
  devices.[N].node_type
    string    设备节点类型。
    - ENDPOINT：非直连设备。
    - GATEWAY：直连设备或网关。
    - UNKNOWN：未知。
  devices.[N].fw_version
    string    设备的固件版本。
  devices.[N].sw_version
    string    设备的软件版本。
  devices.[N].device_sdk_version
    string    设备的sdk信息。
  devices.[N].product_id
    string    设备关联的产品ID，用于唯一标识一个产品模型。
  devices.[N].product_name
    string    设备关联的产品名称。
  devices.[N].groups
    object    设备组列表。
  devices.[N].status
    string    设备的状态。
    - ONLINE：设备在线。
    - OFFLINE：设备离线。
    - ABNORMAL：设备异常。
    - INACTIVE：设备未激活。
    - FROZEN：设备冻结。
  devices.[N].tags
    object    设备的标签列表。
  devices.[N].modules.[N].module_name
    string    模块名称。
  devices.[N].modules.[N].module_version
    string    模块版本号。
  devices.[N].marker
    string    搜索结果记录Id。
  count
    integer    满足查询条件的记录总数(只有条件为select count(*)/count(1)时单独返回)。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "devices": [
    {
      "app_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
      "device_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
      "device_name": "dianadevice",
      "device_sdk_version": "1.1.0",
      "fw_version": "1.1.0",
      "gateway_id": "d4922d8a-6c8e-4396-852c-164aefa6638f",
      "marker": "5c8f3d2d3df1f10d803adbda",
      "node_id": "ABC123456789",
      "node_type": "ENDPOINT",
      "product_id": "b640f4c203b7910fc3cbd446ed437cbd",
      "status": "INACTIVE",
      "sw_version": "1.1.0",
      "tags": [
        {
          "tag_key": "testTagName",
          "tag_value": "testTagValue"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
