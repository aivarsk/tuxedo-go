#ifndef TUXEDO_GO_SHIM_H
#define TUXEDO_GO_SHIM_H

#include <atmi.h>
#include <xatmi.h>

int tuxGoSvrinit(int argc, char **argv);
void tuxGoSvrdone(void);
void tuxGoSvc(TPSVCINFO *svcinfo);

int tux_run_server(int argc, char **argv);
int tux_get_tperrno(void);
void tux_clear_tperrno(void);
char *tux_tpalloc_type(const char *type);
void tux_advertise(const char *name);
void tux_advertisex(const char *name, long flags);
void tux_unadvertise(const char *name);
void tux_return(int rcode, long appret, char *data, long len, TPSVCINFO *svcinfo);

#endif
