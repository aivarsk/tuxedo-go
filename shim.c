#include "shim.h"

#include <atmi.h>

int _tmrunserver(int);
extern struct xa_switch_t tmnull_switch;
extern int _tmbuilt_with_thread_option;

static struct tmdsptchtbl_t go_dispatch[] = {
    {(char *)"", (char *)"GO", tuxGoSvc, 0, 0, NULL},
    {NULL, NULL, NULL, 0, 0, NULL}};

static struct tmsvrargs_t go_svrargs = {
    &tmnull_switch,
    go_dispatch,
    0,
    tuxGoSvrinit,
    tuxGoSvrdone,
    _tmrunserver,
    NULL, NULL, NULL, NULL,
    NULL,
    tpsvrthrinit, tpsvrthrdone, NULL};

int tux_run_server(int argc, char **argv) {
  _tmbuilt_with_thread_option = 1;
  return _tmstartserver(argc, argv, &go_svrargs);
}

char *tux_tpalloc_type(const char *type) {
  return tpalloc((char *)type, NULL, 1024);
}

void tux_clear_tperrno(void) {
  tperrno = 0;
}

int tux_get_tperrno(void) {
  return tperrno;
}

int tux_advertise(const char *name) {
  return tpadvertise((char *)name, tuxGoSvc);
}

int tux_advertisex(const char *name, long flags) {
  return tpadvertisex((char *)name, tuxGoSvc, flags);
}

int tux_unadvertise(const char *name) {
  return tpunadvertise((char *)name);
}

void tux_return(int rcode, long appret, char *data, long len,
                TPSVCINFO *svcinfo) {
  tpreturn(rcode, appret, data, len, 0);
}

static __thread int go_ret_called;
static __thread int go_ret_rcode;
static __thread long go_ret_appret;
static __thread char *go_ret_data;
static __thread long go_ret_len;

void tux_go_ret_begin(void) {
  if (go_ret_data != NULL) {
    tpfree(go_ret_data);
    go_ret_data = NULL;
  }
  go_ret_called = 0;
  go_ret_rcode = TPFAIL;
  go_ret_appret = 0;
  go_ret_len = 0;
}

int tux_go_ret_set(int rcode, long appret, char *data, long len) {
  if (go_ret_called) {
    if (data != NULL) tpfree(data);
    return -1;
  }
  go_ret_called = 1;
  go_ret_rcode = rcode;
  go_ret_appret = appret;
  go_ret_data = data;
  go_ret_len = len;
  return 0;
}

int tux_go_ret_take(int *rcode, long *appret, char **data, long *len) {
  if (!go_ret_called) return 0;
  *rcode = go_ret_rcode;
  *appret = go_ret_appret;
  *data = go_ret_data;
  *len = go_ret_len;
  go_ret_data = NULL;
  go_ret_called = 0;
  return 1;
}
