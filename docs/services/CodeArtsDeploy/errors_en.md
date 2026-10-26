# CodeArtsDeploy (CodeArtsDeploy) Error Codes

This file is the model error code table for all operations of the service CodeArtsDeploy. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| Deploy.00015904 |  | Invalid date format: ${invalid_input_date} | Check the input date format. |
| Deploy.00015903 |  | Non-project member. | Check whether the current user is a project member. |
| Deploy.00015902 |  | Exceeds ${max_time_range}. | Check whether the time span exceeds the maximum range. |
| Deploy.00015901 |  | Invalid time range: ${start_date} - ${end_date} | Check the time range. For example, the start time cannot be later than the end time. |
| Deploy.00010429 |  | Too many requests. Try again later. | Try again later. |
| Deploy.00011154 |  | No permissions. | Check whether you have the permission to perform this operation. |
| Deploy.00011001 |  | Duplicate application. | Ensure that the application name is correct and try again. |
| Deploy.00011020 |  | This application does not exist. | Ensure that the application exists and try again. |
| Deploy.00011027 |  | The application is being deployed. | Try again later. |
| Deploy.00011042 |  | The draft application cannot be executed. | Save the draft as a formal application and try again. |
| Deploy.00011129 |  | Too many applications for the tenant. | Delete some applications and try again. |
| Deploy.00011155 |  | Real-time authentication incomplete. | Please perform real-name authentication before access. |
| Deploy.00011156 |  | No atomic operations enabled. | Ensure that the atomic operation is correct and try again later. |
| Deploy.00011161 |  | The application is being deployed. | Stop deploying the application and try again. |
| Deploy.00011602 |  | No templates found. | Ensure that the template exists and try again. |
| Deploy.00015002 |  | One or more request parameters are invalid. | Ensure that the parameters are correct and try again. |
| Deploy.00015829 |  | The application is being deployed. | Try again after the application deployment is complete. |
| Deploy.00021008 |  | Invalid password input. | Enter a correct password. |
| Deploy.00021102 |  | Duplicate host cluster name. | Change the host cluster name and try again. |
| Deploy.00021205 |  | Insufficient permissions to create a host. | Apply for the permission and try again. |
| Deploy.00021106 |  | Duplicate host name. | Change the host name and try again. |
| Deploy.00021108 |  | The host does not exist. | Ensure that the host to be queried exists in the host cluster. |
| Deploy.00021111 |  | Delete host cluster failed. Host cluster contains host. | Delete host from host cluster first. |
| Deploy.00021112 |  | Only host in this host cluster can be selected. | Select host in this host cluster and try again. |
| Deploy.00021113 |  | Too many host clusters are deployed in the project. | Delete unnecessary host clusters and try again. |
| Deploy.00021114 |  | Inconsistent host OS and cluster OS. | Ensure that the host and host cluster use the same OS and try again. |
| Deploy.00021115 |  | Max. hosts in host cluster: 1,000 | Delete unnecessary hosts and try again. |
| Deploy.00021116 |  | Duplicate IP addresses and port numbers in the host cluster. | Ensure that the IP address is correct and try again. |
| Deploy.00021117 |  | Host of this proxy not deleted. | Delete the host of this proxy first. |
| Deploy.00021123 |  | Host selected not found in current cluster. | Ensure that the host to be modified is in the current host cluster and try again. |
| Deploy.00021135 |  | The value of auth_region is inconsistent with the transferred region information. | Ensure that the transferred region information is correct. |
| Deploy.00021200 |  | Insufficient permissions to create a host cluster. | Confirm the permission and try again. |
| Deploy.00021201 |  | Insufficient permissions to delete a host cluster. | Add the permission and try again. |
| Deploy.00021202 |  | Insufficient permissions to modify host cluster. | Add the permission and try again. |
| Deploy.00021203 |  | Insufficient permissions. | Apply for the permission and try again. |
| Deploy.00021204 |  | Real-time authentication incomplete. | Authenticate your real name and try again. |
| Deploy.00021206 |  | Insufficient permissions to delete a host. | Add the permission and try again. |
| Deploy.00021207 |  | Insufficient permissions to update a host. | Add the permission and try again. |
| Deploy.00016902 |  | Project not found. | Check the project ID and try again. |
| Deploy.00016903 |  | Invalid project name. | Check the project name and try again. |
| Deploy.00016905 |  | Parameter type required with parameter name. | Check whether the parameter type is correct. |
| Deploy.00016906 |  | Incorrect enumerated value. | Check whether the entered enumerated value exists. |
| Deploy.00015905 |  | Non-static parameters of host clusters and enumeration types cannot be empty. | Check whether the non-static parameters of host clusters and enumeration types are empty. |
| Deploy.00011303 |  | No execution records. | Perform the operation after confirmation. |
| Deploy.00015158 |  | Role not found. | Confirm the role before performing the operation. |
| Deploy.00015834 |  | Not enough time for deployment. Upgrade the package. | Upgrade the package. |
| Deploy.00015835 |  | Your package is frozen since expiring. | Renew it to restore functionality. |
| Deploy.00015836 |  | Frozen resource for legal reasons. Related functions are unavailable. | Contact customer service. |
| Deploy.00015837 |  | Frozen resource for security reasons. Related functions are unavailable. | Contact customer service. |
| Deploy.00015838 |  | Frozen tenant of this project. Related functions are unavailable. | Contact the tenant administrator to unfreeze the tenant and try again. |
| Deploy.00015839 |  | Expired tenant package of current project. Related functions have been frozen. | Contact the tenant administrator to renew the subscription and try again. |
| Deploy.00015840 |  | Free trial unavailable. CodeArts package already exists. | Trial already enabled. |
| Deploy.00015841 |  | Free trial unavailable. No single service package purchased yet. | Purchase a package first. |
| Deploy.00015842 |  | Trial has expired. | Contact customer service. |
| Deploy.00015850 |  | Frozen account for legal reasons. Related functions are unavailable. | Contact customer service. |
| Deploy.00015851 |  | Frozen account for security reasons. Related functions are unavailable. | Contact customer service. |
| Deploy.00015852 |  | Frozen account due to no real-name authentication. Related functions are unavailable. | Authenticate your real name and try again. |
| Deploy.00015853 |  | The tenant account is frozen and its functions are unavailable. To restore functionality, contact the tenant administrator to unfreeze it. | Contact the tenant administrator to unfreeze it. |
| Deploy.00016901 |  | Max. 500 characters. | Confirm the custom parameter description first. |
| Deploy.00021119 |  | The proxies of some hosts do not exist. | Ensure that the agent exists and try again. |
| Deploy.00021124 |  | Duplicate IP address. | Ensure all hosts have unique IP addresses in the host cluster and try again. |
| Deploy.00021132 |  | Test up to 100 hosts at a time. | Ensure that the number of hosts in a connectivity test does not exceed 100 and try again. |
| Deploy.00021209 |  | Insufficient permissions to copy a host. | Add the permission and try again. |
| Deploy.00021404 |  | Insufficient permissions. | Add the permission and try again. |
| Deploy.00021412 |  | Current host cluster not associated with any application. | Associate applications and try again. |
| Deploy.00021413 |  | Duplicate host under the application. | Ensure that no duplicate host exists in the application and try again. |
| Deploy.00021414 |  | Query application information failed. | Ensure that the application exists and try again. |
| Deploy.00021415 |  | No proxy host. | Ensure that the proxy host exists and try again. |
| Deploy.00021419 |  | Host cluster type and application resource pool type do not match. | Ensure that the type of the host cluster is the same as that of the application resource pool and try again. |
| Deploy.00021420 |  | No application. | Ensure that the application exists and try again. |
| Deploy.00021421 |  | Host cluster associated with applications. | Ensure that the host cluster is not associated with any application and try again. |
| Deploy.00021422 |  | Duplicate host cluster name. | Change the host cluster name and try again. |
| Deploy.00021423 |  | The host cluster does not exist. | Ensure that the host cluster exists and try again. |
| Deploy.00021426 |  | No permissions to update the host cluster. | Add the permission and try again. |
| Deploy.00021427 |  | No permissions to delete the host cluster. | Add the permission and try again. |
| Deploy.00021429 |  | Only create proxy servers and bind hosts to proxy servers in a host cluster for proxy mode. | Ensure that the host type meets the requirements and try again. |
| Deploy.00021430 |  | Cannot create proxy servers or bind hosts to proxy servers in a host cluster for non-proxy mode. | Ensure that the host type meets the requirements and try again. |
| Deploy.00021431 |  | Delete host cluster failed. The host cluster is associated with environments. | Ensure that the host cluster is not associated with any environment and try again. |
| Deploy.00021432 |  | Delete host cluster failed. Host cluster contains host. | Delete all hosts from the host cluster and try again. |
| Deploy.00021435 |  | No permissions to create an environment. | Add the permission and try again. |
| Deploy.00021436 |  | No permissions to edit an environment. | Add the permission and try again. |
| Deploy.00021437 |  | No permissions to delete an environment. | Add the permission and try again. |
| Deploy.00021438 |  | No environment. | Ensure that the environment exists and try again. |
| Deploy.00021442 |  | Max. 100 environments in application. | Ensure that the number of environments in the app does not exceed the upper limit and try again. |
| Deploy.00021443 |  | Duplicate environment name. | Change the environment name and try again. |
| Deploy.00021445 |  | Insufficient permissions to query an environment. | Add the permission and try again. |
| Deploy.00021447 |  | Host of this proxy not deleted. | Delete the proxied host and try again. |
| Deploy.00021448 |  | Insufficient permissions to import a host. | Add the permission and try again. |
| Deploy.00021452 |  | Insufficient permissions to check an imported host. | Add the permission and try again. |
| Deploy.00021454 |  | Duplicate data in imported host. | Ensure that no duplicate data exists and try again. |
| Deploy.00021455 |  | Duplicate host in application. | Do not import data repeatedly. |
| Deploy.00021456 |  | Import proxy failed. | Import a non-proxy. |
| Deploy.00021457 |  | No imported host. | Ensure that the host to be imported exists and try again. |
| Deploy.00021458 |  | Max. 200 imported hosts in environment. | Ensure that the number of hosts in the environment does not reach the upper limit and try again. |
| Deploy.00021459 |  | Different environment OS and the host cluster OS. | Ensure that the environment OS is the same as that of the host cluster and try again. |
| Deploy.00021461 |  | The proxy is being used. | Ensure that the proxy is not in use and try again. |
| Deploy.00021462 |  | Proxy and host IP addresses must be different. | Ensure that the IP address of the proxy is different from that of the target host and try again. |
| Deploy.00021463 |  | Insufficient permissions to create host in target cluster. | Add the permission and try again. |
| Deploy.00021464 |  | Host selected not found in current cluster. | Ensure that the host cluster contains hosts and try again. |
| Deploy.00021465 |  | Duplicate hosts exist in the hosts (IP & port) to be copied. | Ensure that the IP address and port number of the host to be copied are unique and try again. |
| Deploy.00021466 |  | Inconsistent host OS and cluster OS. | Ensure that the host OS is the same as that of the host cluster and try again. |
| Deploy.00021467 |  | Duplicate host (same IP address, port number, and login user). | Ensure that the same host does not exist in the host cluster and try again. |
| Deploy.00021468 |  | Hosts to be cloned do not meet requirements. | Ensure that the host to be cloned meets the requirements and try again. |
| Deploy.00021469 |  | Host cluster has too many hosts. | Ensure that the number of hosts in the host cluster does not exceed 200 and try again. |
| Deploy.00021470 |  | Project's host cluster has too many (>1000) hosts. | Ensure that the number of host clusters in the project does not exceed 1,000 and try again. |
| Deploy.00021471 |  | Insufficient permissions to view an application. | Add the permission and try again. |
| Deploy.00021472 |  | Invalid region. | Ensure that the region is normal and try again. |
| Deploy.00021473 |  | Target project and current project do not belong to same tenant. | Ensure that the target project and the current project belong to the same tenant and try again. |
| Deploy.00021474 |  | Duplicate proxy name. | Use a unique proxy name and try again. |
| Deploy.00021476 |  | Intranet secure access enabled. Use executor from self-hosted resource pool. | Use executor from self-hosted resource pool to try again. |
| Deploy.00021478 |  | Project not found. | Use an existing project and try again. |
| Deploy.00021479 |  | Role not found. | Use a normal role and try again. |
| Deploy.00021481 |  | Cloning target hosts to the target cluster. Try again later. | Try again later. |
| Deploy.00021482 |  | Application disabled. | Cancel the disabling and try again. |
| Deploy.00021484 |  | No permissions for this self-hosted resource pool. | Add the permission and try again. |
| Deploy.00060013 |  | Query permissions failed. | Check whether you have the permission to perform this operation. |
| Deploy.00060014 |  | Maintain permissions failed. | Contact customer service. |
| Deploy.00060015 |  | Query role information failed. | Perform the operation after confirmation. |
| Deploy.00060016 |  | DevUC authentication failed. | Contact customer service. |
| Deploy.00060017 |  | Operation type not found. | Perform the operation after confirmation. |
| Deploy.00060021 |  | No basic application information. | Check whether the application exists. |
| Deploy.00060022 |  | No deployed application. | Check whether the application information is correct. |
| Deploy.00060023 |  | No application orchestration information. | Check whether the application information is correct. |
| Deploy.00060031 |  | No modify permission. | Disable the project permissions of the application first. |
| Deploy.00060032 |  | Project-level permission not changed. | Perform the operation after confirmation. |
| Deploy.00060103 |  | Max. 128 characters. | Reduce the length of the application name. |
| Deploy.00060104 |  | Max. 128 characters. | Reduce the length of the template name. |
| Deploy.00060108 |  | Select an environment first. | Select an environment first. |
| Deploy.00060109 |  | Select an application first. | Select an application first. |
| Deploy.00060110 |  | Select a component first. | Select a component first. |
| Deploy.00060111 |  | Select a component instance first. | Select a component instance first. |
| Deploy.00060203 |  | Duplicate name. | Check whether the name already exists. |
| Deploy.00060204 |  | Too many groups (Max. 200) | Delete unnecessary groups and try again. |
| Deploy.00060205 |  | Max. 3 group layers. | Delete unnecessary layers and try again. |
| Deploy.00060207 |  | No such group. | Confirm and then try again. |
| Deploy.00060209 |  | Group cannot be moved. | Confirm and then try again. |
| Deploy.00060211 |  | Insufficient permissions. | Contact your administrator. |
| Deploy.00060212 |  | Invalid project ID. | Check the project ID and try again. |
| Deploy.00060217 |  | Requested path not found | Confirm and then try again. |
| Deploy.00060218 |  | The environment is being deployed. Stop this deployment or try again later. | Stop the deployment task that is being executed and try again. |
| Deploy.00060220 |  | Application disabled. | Check the application permission and try again. |
| Deploy.00060221 |  | No permissions for this self-hosted resource pool. | Apply for the permission first. |
| Deploy.00060222 |  | Some application permissions in this project are being updated. Try again later. | Try again later. |
| Deploy.00021141 |  | Target cluster not found. | Ensure that the target host cluster exists and try again. |
| Deploy.00021485 |  | IAM authentication failed. | Check whether the user has the IAM permission. |
| Deploy.00021486 |  | The value of agency_urn cannot be empty. | After IAM 5.0 is enabled, associate an agency URN when creating or editing an application. |
| Deploy.00021487 |  | Only agencies of the current tenant can be associated. | When creating or editing an application, associate an agency of the current tenant. |
| Deploy.00021488 |  | The agency was not found or the delegated party is not CodeArts Deploy. | When creating or editing an application, associate an agency whose delegated party is CodeArts Deploy. |
| Deploy.00021001 |  | Request parameters are abnormal. | Check whether the request parameters meet the requirements. |

